package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/sasha2004-art/quiet-signal-317/internal/auth"
	"github.com/sasha2004-art/quiet-signal-317/internal/catalog"
	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

const maxBodyBytes = 4 << 10

type Config struct {
	AllowedOrigins []string
	CookieSecure   bool
	RateLimitRPS   int
	Auth           *auth.Service
}

type API struct {
	mgr     *room.Manager
	catalog *catalog.Catalog
	cfg     Config
	limiter *limiter
	auth    *auth.Service
}

func NewAPI(mgr *room.Manager, cat *catalog.Catalog, cfg Config) *API {
	if cfg.RateLimitRPS <= 0 {
		cfg.RateLimitRPS = 20
	}
	return &API{
		mgr:     mgr,
		catalog: cat,
		cfg:     cfg,
		limiter: newLimiter(cfg.RateLimitRPS),
		auth:    cfg.Auth,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("http.write_json", "err", err)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing json")
	}
	return nil
}

func (a *API) snapshot(r *http.Request, state room.State, pid string) snapshotDTO {
	return snapshotDTO{
		Room:  state,
		You:   a.meFor(r, pid),
		Games: a.catalog.Games(),
		Seq:   state.Seq,
	}
}

func (a *API) meFor(r *http.Request, pid string) meDTO {
	me := meDTO{PID: pid}
	if account, ok := a.account(r); ok {
		me.Account = &accountDTO{
			DisplayName: account.Name,
			AvatarURL:   account.AvatarURL,
		}
	}
	return me
}
