package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/auth"
	"github.com/sasha2004-art/quiet-signal-317/internal/catalog"
	"github.com/sasha2004-art/quiet-signal-317/internal/db"
	"github.com/sasha2004-art/quiet-signal-317/internal/httpapi"
	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

func main() {
	addr := env("ADDR", "127.0.0.1:8080")

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLevel(env("LOG_LEVEL", "info")),
	}))
	slog.SetDefault(logger)

	cat, err := catalog.New()
	if err != nil {
		logger.Error("catalog.load", "err", err)
		os.Exit(1)
	}
	store, storeErr := db.New(env("DB_PATH", "./data/quiet_signal.db"))
	if storeErr != nil {
		logger.Error("db.init", "err", storeErr, "mode", "memory-only")
		store = nil
	}
	if store != nil {
		if raw, err := store.LoadCatalogSnapshot(); err == nil && len(raw) > 0 {
			var cached []catalog.Game
			if err := json.Unmarshal(raw, &cached); err == nil {
				if err := cat.LoadSnapshot(cached); err != nil {
					logger.Warn("catalog.cache.invalid", "err", err)
				} else {
					logger.Info("catalog.cache.loaded", "games", len(cached))
				}
			}
		}
	}

	catalogSource := strings.ToLower(env("CATALOG_SOURCE", "yandex"))
	if catalogSource == "yandex" {
		cat.EnableSource(catalog.NewYandexSource(catalog.YandexConfig{
			BaseURL:        env("YANDEX_CATALOG_URL", "https://yandex.ru/games/api"),
			TagIDs:         envInts("YANDEX_CATALOG_TAGS", []int{177, 957}),
			MaxGames:       envInt("YANDEX_CATALOG_MAX_GAMES", 5),
			MaxPages:       envInt("YANDEX_CATALOG_MAX_PAGES", 2),
			OnlyOnline:     envBool("YANDEX_CATALOG_ONLINE_ONLY", false),
			MinRatingCount: envInt("YANDEX_CATALOG_MIN_RATINGS", 0),
		}))
		logger.Info("catalog.source", "source", "yandex", "tags", env("YANDEX_CATALOG_TAGS", "177,957"))
	}
	roomTTL := parseDuration(env("ROOM_TTL", "6h"), 6*time.Hour)
	mgr := room.NewManager(roomTTL, envInt("MAX_PARTICIPANTS", 8))

	var roomWriter *db.RoomStateWriter
	if store != nil {
		roomWriter = db.NewRoomStateWriter(store, logger)
		mgr.SetPersister(roomWriter)

		if records, err := store.LoadRoomStates(); err != nil {
			logger.Warn("rooms.restore.load", "err", err)
		} else if restored := mgr.RestoreStates(records); restored > 0 {
			logger.Info("rooms.restored", "count", restored, "saved", len(records))
		}
		// Комнаты, сохранённые до появления room_states, поднимаем по метаданным.
		if recs, err := store.ListPersistentRooms(); err == nil {
			for _, rec := range recs {
				mgr.RestorePersistentRoom(rec.Code, rec.HostPID, rec.Name, rec.GameID)
			}
		}
		if removed, err := store.DeleteOldRoomStates(time.Now().Add(-roomTTL)); err == nil && removed > 0 {
			logger.Info("rooms.restore.pruned", "count", removed)
		}
	}

	var authSvc *auth.Service
	if envBool("AUTH_ENABLED", false) {
		var authStore auth.Store
		if store != nil {
			authStore = store
		}
		svc, authErr := auth.NewService(auth.Config{
			OAuth: auth.OAuthConfig{
				ClientID:     env("YANDEX_OAUTH_CLIENT_ID", ""),
				ClientSecret: env("YANDEX_OAUTH_CLIENT_SECRET", ""),
				RedirectURI:  env("YANDEX_OAUTH_REDIRECT_URI", ""),
			},
			SessionTTL: parseDuration(env("AUTH_SESSION_TTL", "720h"), 720*time.Hour),
			PendingTTL: parseDuration(env("AUTH_PENDING_TTL", "10m"), 10*time.Minute),
			Store:      authStore,
		})
		if authErr != nil {
			logger.Warn("auth.disabled", "err", authErr)
		} else {
			authSvc = svc
			authSvc.LoadCache()
			logger.Info("auth.enabled", "redirect", env("YANDEX_OAUTH_REDIRECT_URI", ""), "sessions_persisted", authStore != nil)
		}
	}

	cfg := httpapi.Config{
		AllowedOrigins: splitCSV(env("ALLOWED_ORIGINS", "http://127.0.0.1:8080,http://localhost:8080")),
		CookieSecure:   envBool("COOKIE_SECURE", false),
		RateLimitRPS:   envInt("RATE_LIMIT_RPS", 20),
		DBPath:         env("DB_PATH", "./data/quiet_signal.db"),
		Store:          store,
		Auth:           authSvc,
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewRouter(mgr, cat, cfg),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
		// SSE — долгоживущий ответ; глобальный WriteTimeout рвёт поток.
		WriteTimeout: 0,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if catalogSource == "yandex" {
		go refreshCatalog(ctx, cat, store, parseDuration(env("YANDEX_CATALOG_REFRESH", "30m"), 30*time.Minute), logger)
	}

	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if n := mgr.GC(); n > 0 {
					logger.Info("gc.rooms", "removed", n)
				}
				if authSvc != nil {
					authSvc.GC()
				}
			}
		}
	}()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server.start", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		logger.Info("server.stop", "reason", "signal")
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server.failed", "err", err)
			os.Exit(1)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server.shutdown", "err", err)
	}

	// Сбрасываем комнаты на диск до закрытия БД: после рестарта они вернутся.
	if roomWriter != nil {
		roomWriter.Close()
	}
	if store != nil {
		if err := store.Close(); err != nil {
			logger.Error("db.close", "err", err)
		}
	}
}

func refreshCatalog(ctx context.Context, cat *catalog.Catalog, store *db.Store, interval time.Duration, logger *slog.Logger) {
	refresh := func() {
		refreshCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := cat.Refresh(refreshCtx); err != nil {
			logger.Warn("catalog.refresh", "source", "yandex", "err", err)
			return
		}
		cat.AnnotateEmbeddable(refreshCtx)
		games := cat.Games()
		logger.Info("catalog.refresh", "source", "yandex", "games", len(games))
		if store != nil {
			if raw, err := cat.SnapshotJSON(); err == nil {
				if err := store.SaveCatalogSnapshot(raw); err != nil {
					logger.Warn("catalog.cache.save", "err", err)
				}
			}
		}
	}

	refresh()
	if interval <= 0 {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refresh()
		}
	}
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	raw := env(key, "")
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	raw := env(key, "")
	if raw == "" {
		return fallback
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return b
}

// envInts парсит "177,957"; при любой ошибке возвращает fallback.
func envInts(key string, fallback []int) []int {
	raw := env(key, "")
	if raw == "" {
		return fallback
	}
	parts := strings.Split(raw, ",")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n <= 0 {
			return fallback
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

func parseDuration(raw string, fallback time.Duration) time.Duration {
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
