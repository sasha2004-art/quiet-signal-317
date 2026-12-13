package main

import (
	"context"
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
	catalogSource := strings.ToLower(env("CATALOG_SOURCE", "yandex"))
	if catalogSource == "yandex" {
		cat.EnableSource(catalog.NewYandexSource(catalog.YandexConfig{
			BaseURL:    env("YANDEX_CATALOG_URL", "https://yandex.ru/games/api"),
			TagID:      envInt("YANDEX_CATALOG_TAG", 177),
			MaxGames:   envInt("YANDEX_CATALOG_MAX_GAMES", 5),
			OnlyOnline: envBool("YANDEX_CATALOG_ONLINE_ONLY", false),
		}))
		logger.Info("catalog.source", "source", "yandex", "tag", envInt("YANDEX_CATALOG_TAG", 177))
	}
	mgr := room.NewManager(parseDuration(env("ROOM_TTL", "6h"), 6*time.Hour), envInt("MAX_PARTICIPANTS", 8))

	var authSvc *auth.Service
	if envBool("AUTH_ENABLED", false) {
		svc, authErr := auth.NewService(auth.Config{
			OAuth: auth.OAuthConfig{
				ClientID:     env("YANDEX_OAUTH_CLIENT_ID", ""),
				ClientSecret: env("YANDEX_OAUTH_CLIENT_SECRET", ""),
				RedirectURI:  env("YANDEX_OAUTH_REDIRECT_URI", ""),
			},
			SessionTTL: parseDuration(env("AUTH_SESSION_TTL", "720h"), 720*time.Hour),
			PendingTTL: parseDuration(env("AUTH_PENDING_TTL", "10m"), 10*time.Minute),
		})
		if authErr != nil {
			logger.Warn("auth.disabled", "err", authErr)
		} else {
			authSvc = svc
			logger.Info("auth.enabled", "redirect", env("YANDEX_OAUTH_REDIRECT_URI", ""))
		}
	}

	cfg := httpapi.Config{
		AllowedOrigins: splitCSV(env("ALLOWED_ORIGINS", "http://127.0.0.1:8080,http://localhost:8080")),
		CookieSecure:   envBool("COOKIE_SECURE", false),
		RateLimitRPS:   envInt("RATE_LIMIT_RPS", 20),
		DBPath:         env("DB_PATH", "./data/quiet_signal.db"),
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
		go refreshCatalog(ctx, cat, parseDuration(env("YANDEX_CATALOG_REFRESH", "0"), 0), logger)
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
		os.Exit(1)
	}
}

func refreshCatalog(ctx context.Context, cat *catalog.Catalog, interval time.Duration, logger *slog.Logger) {
	refresh := func() {
		refreshCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		if err := cat.Refresh(refreshCtx); err != nil {
			logger.Warn("catalog.refresh", "source", "yandex", "err", err)
			return
		}
		logger.Info("catalog.refresh", "source", "yandex", "games", len(cat.Games()))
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
