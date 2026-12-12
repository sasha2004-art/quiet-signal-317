package httpapi

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/sasha2004-art/quiet-signal-317/internal/auth"
	"github.com/sasha2004-art/quiet-signal-317/internal/catalog"
	"github.com/sasha2004-art/quiet-signal-317/internal/db"
	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

// NewRouter собирает маршруты приложения.
func NewRouter(mgr *room.Manager, cat *catalog.Catalog, cfg Config) http.Handler {
	store, err := db.New("./data/quiet_signal.db")
	if err != nil {
		slog.Error("db.init", "err", err)
	} else {
		if recs, err := store.ListPersistentRooms(); err == nil {
			for _, rec := range recs {
				mgr.RestorePersistentRoom(rec.Code, rec.HostPID, rec.Name, rec.GameID)
			}
		}
	}
	authSvc := auth.New(store)
	api := NewAPI(mgr, cat, authSvc, cfg)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/register", api.registerHandler)
	mux.HandleFunc("POST /api/auth/login", api.loginHandler)
	mux.HandleFunc("GET /api/auth/me", api.meHandler)
	mux.HandleFunc("POST /api/auth/logout", api.logoutHandler)
	mux.HandleFunc("GET /api/users", api.listUsersHandler)
	mux.HandleFunc("GET /api/invites/pending", api.getPendingInvitesHandler)
	mux.HandleFunc("GET /api/user/events", api.streamUserEvents)
	mux.HandleFunc("POST /api/rooms", api.createRoom)
	mux.HandleFunc("POST /api/rooms/{code}/join", api.joinRoom)
	mux.HandleFunc("GET /api/rooms/{code}", api.getRoom)
	mux.HandleFunc("GET /api/rooms/{code}/events", api.streamEvents)
	mux.HandleFunc("GET /api/rooms/{code}/log", api.roomLog)
	mux.HandleFunc("POST /api/rooms/{code}/game", api.changeGame)
	mux.HandleFunc("POST /api/rooms/{code}/ready", api.setReady)
	mux.HandleFunc("POST /api/rooms/{code}/launch", api.launchGame)
	mux.HandleFunc("POST /api/rooms/{code}/chat", api.sendChat)
	mux.HandleFunc("POST /api/rooms/{code}/in-game", api.setInGame)
	mux.HandleFunc("POST /api/rooms/{code}/game-time", api.updateGameTime)
	mux.HandleFunc("POST /api/rooms/{code}/invite", api.inviteUser)
	mux.HandleFunc("POST /api/rooms/{code}/leave", api.leaveRoom)
	mux.HandleFunc("GET /api/catalog", api.catalogHandler)
	mux.HandleFunc("POST /api/catalog/add", api.addGameHandler)
	mux.HandleFunc("GET /api/healthz", api.health)

	mux.HandleFunc("/api/", handleAPINotFound)
	mux.Handle("/", spaHandler())

	return recoverMiddleware(api.withOrigin(mux))
}

func handleAPINotFound(w http.ResponseWriter, _ *http.Request) {
	writeAPIError(w, http.StatusNotFound, "not_found", "unknown api route", nil, nil)
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("http.panic", "path", r.URL.Path, "panic", rec, "stack", string(debug.Stack()))
				writeAPIError(w, http.StatusInternalServerError, "internal", "internal server error", nil, nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
