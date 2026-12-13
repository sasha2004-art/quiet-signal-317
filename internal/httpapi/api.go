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
	// DBPath — путь к файлу SQLite; пустая строка означает значение по умолчанию.
	DBPath string
}

type API struct {
	mgr     *room.Manager
	catalog *catalog.Catalog
	auth    *auth.Service
	userHub *UserHub
	cfg     Config
	limiter *limiter
}

func NewAPI(mgr *room.Manager, cat *catalog.Catalog, authSvc *auth.Service, cfg Config) *API {
	if cfg.RateLimitRPS <= 0 {
		cfg.RateLimitRPS = 20
	}
	if authSvc == nil {
		authSvc = auth.New(nil)
	}
	return &API{
		mgr:     mgr,
		catalog: cat,
		auth:    authSvc,
		userHub: NewUserHub(),
		cfg:     cfg,
		limiter: newLimiter(cfg.RateLimitRPS),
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

func (a *API) snapshot(state room.State, pid string) snapshotDTO {
	return snapshotDTO{
		Room:  state,
		You:   meDTO{PID: pid},
		Games: a.catalog.Games(),
		Seq:   state.Seq,
	}
}
