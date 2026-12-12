package httpapi

import (
	"net/http"
	"strings"

	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

const pidCookie = "pid"

func (a *API) ensurePID(w http.ResponseWriter, r *http.Request) (string, error) {
	if pid, ok := a.readPID(r); ok {
		return pid, nil
	}
	pid, err := room.NewPID()
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     pidCookie,
		Value:    pid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.cfg.CookieSecure,
		MaxAge:   7 * 24 * 60 * 60,
	})
	return pid, nil
}

func (a *API) readPID(r *http.Request) (string, bool) {
	c, err := r.Cookie(pidCookie)
	if err != nil || !validPID(c.Value) {
		return "", false
	}
	return c.Value, true
}

func validPID(value string) bool {
	if len(value) < 20 || len(value) > 128 {
		return false
	}
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_':
		default:
			return false
		}
	}
	return !strings.Contains(value, "=")
}
