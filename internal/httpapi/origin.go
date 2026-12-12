package httpapi

import (
	"net/http"
	"strings"
)

func (a *API) withOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}

		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}
		for _, allowed := range a.cfg.AllowedOrigins {
			if allowed == "*" || strings.EqualFold(strings.TrimRight(allowed, "/"), strings.TrimRight(origin, "/")) {
				next.ServeHTTP(w, r)
				return
			}
		}
		writeAPIError(w, http.StatusForbidden, "forbidden_origin", "Origin не разрешён", nil, nil)
	})
}
