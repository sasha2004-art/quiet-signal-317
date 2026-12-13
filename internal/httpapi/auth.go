package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/auth"
)

const (
	sessionCookie = "sid"
	stateCookie   = "oauth_state"
)

type meResponse struct {
	Enabled       bool        `json:"enabled"`
	Authenticated bool        `json:"authenticated"`
	Account       *accountDTO `json:"account,omitempty"`
}

func (a *API) authStart(w http.ResponseWriter, r *http.Request) {
	if a.auth == nil {
		writeAPIError(w, http.StatusNotFound, "auth_disabled", "Вход через Яндекс ID выключен", nil, nil)
		return
	}
	returnTo := safeReturnTo(r.URL.Query().Get("returnTo"))
	redirect, err := a.auth.Begin(returnTo)
	if err != nil {
		slog.Error("auth.begin", "err", err)
		writeAPIError(w, http.StatusInternalServerError, "internal", "Не удалось начать вход", nil, nil)
		return
	}
	state, err := stateFromRedirect(redirect)
	if err != nil {
		slog.Error("auth.begin", "err", err)
		writeAPIError(w, http.StatusInternalServerError, "internal", "Не удалось начать вход", nil, nil)
		return
	}
	a.setStateCookie(w, state)
	http.Redirect(w, r, redirect, http.StatusFound)
}

func (a *API) authCallback(w http.ResponseWriter, r *http.Request) {
	if a.auth == nil {
		writeAPIError(w, http.StatusNotFound, "auth_disabled", "Вход через Яндекс ID выключен", nil, nil)
		return
	}
	if oauthErr := r.URL.Query().Get("error"); oauthErr != "" {
		slog.Warn("auth.callback", "oauth_error", oauthErr)
		a.clearStateCookie(w)
		http.Redirect(w, r, "/?auth=denied", http.StatusFound)
		return
	}
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	if code == "" || state == "" {
		a.clearStateCookie(w)
		http.Redirect(w, r, "/?auth=error", http.StatusFound)
		return
	}
	// state должен совпасть с cookie, иначе это login CSRF.
	stateCookieValue, err := r.Cookie(stateCookie)
	if err != nil || stateCookieValue.Value != state {
		slog.Warn("auth.callback", "err", "state cookie mismatch")
		a.clearStateCookie(w)
		http.Redirect(w, r, "/?auth=error", http.StatusFound)
		return
	}
	a.clearStateCookie(w)

	session, _, returnTo, err := a.auth.Finish(r.Context(), code, state)
	if err != nil {
		slog.Warn("auth.callback", "err", err)
		http.Redirect(w, r, "/?auth=error", http.StatusFound)
		return
	}
	a.setSessionCookie(w, session)
	http.Redirect(w, r, safeReturnTo(returnTo), http.StatusFound)
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	if a.auth == nil {
		writeJSON(w, http.StatusOK, meResponse{Enabled: false})
		return
	}
	account, ok := a.account(r)
	if !ok {
		writeJSON(w, http.StatusOK, meResponse{Enabled: true})
		return
	}
	writeJSON(w, http.StatusOK, meResponse{
		Enabled:       true,
		Authenticated: true,
		Account: &accountDTO{
			Login:       account.Login,
			DisplayName: account.Name,
			AvatarURL:   account.AvatarURL,
		},
	})
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	if a.auth == nil {
		writeAPIError(w, http.StatusNotFound, "auth_disabled", "Вход через Яндекс ID выключен", nil, nil)
		return
	}
	if id, ok := a.readSessionID(r); ok {
		a.auth.Logout(id)
	}
	a.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) account(r *http.Request) (auth.Account, bool) {
	if a.auth == nil {
		return auth.Account{}, false
	}
	id, ok := a.readSessionID(r)
	if !ok {
		return auth.Account{}, false
	}
	return a.auth.AccountBySession(id)
}

func (a *API) readSessionID(r *http.Request) (string, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil || !validPID(c.Value) {
		return "", false
	}
	return c.Value, true
}

func (a *API) setSessionCookie(w http.ResponseWriter, session auth.Session) {
	ttl := a.auth.SessionTTL()
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    session.ID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.cfg.CookieSecure,
		MaxAge:   int(ttl / time.Second),
		Expires:  session.ExpiresAt,
	})
}

func (a *API) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.cfg.CookieSecure,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})
}

func (a *API) setStateCookie(w http.ResponseWriter, state string) {
	http.SetCookie(w, &http.Cookie{
		Name:     stateCookie,
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.cfg.CookieSecure,
		MaxAge:   int(a.auth.PendingTTL() / time.Second),
	})
}

func (a *API) clearStateCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     stateCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.cfg.CookieSecure,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})
}

func stateFromRedirect(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	state := u.Query().Get("state")
	if state == "" {
		return "", errors.New("oauth redirect without state")
	}
	return state, nil
}

// safeReturnTo пропускает только относительные пути внутри приложения.
func safeReturnTo(raw string) string {
	if raw == "" {
		return "/"
	}
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.ContainsAny(raw, "\\\r\n") {
		return "/"
	}
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" {
		return "/"
	}
	return u.String()
}

func (a *API) listUsersHandler(w http.ResponseWriter, r *http.Request) {
	if a.auth == nil {
		writeJSON(w, http.StatusOK, map[string]any{"users": []userDTO{}})
		return
	}
	if _, ok := a.account(r); !ok {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Войдите через Яндекс ID", nil, nil)
		return
	}
	roomCode := r.URL.Query().Get("roomCode")
	dtos := make([]userDTO, 0)
	for _, account := range a.auth.Accounts() {
		if account.Login == "" {
			continue
		}
		status := "available"
		if a.mgr.IsUserBusyInOtherRoom(account.Login, roomCode) {
			status = "in_other_room"
		}
		dtos = append(dtos, userDTO{
			ID:        account.ID,
			Username:  account.Login,
			Name:      account.Name,
			CreatedAt: account.CreatedAt.UTC().Format(time.RFC3339),
			Status:    status,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": dtos})
}

func (a *API) getPendingInvitesHandler(w http.ResponseWriter, r *http.Request) {
	account, ok := a.account(r)
	if !ok || a.store == nil {
		writeJSON(w, http.StatusOK, map[string]any{"invites": []any{}})
		return
	}
	invites, err := a.store.GetPendingInvites(account.Login)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"invites": []any{}})
		return
	}
	out := make([]inviteDTO, 0, len(invites))
	for _, inv := range invites {
		out = append(out, inviteDTO{
			InviteID:   inv.ID,
			RoomCode:   inv.RoomCode,
			FromPID:    inv.FromPID,
			FromName:   inv.FromName,
			ToUsername: inv.ToUsername,
			CreatedAt:  inv.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"invites": out})
}

func (a *API) dismissInviteHandler(w http.ResponseWriter, r *http.Request) {
	account, ok := a.account(r)
	if !ok || a.store == nil {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Не авторизован", nil, nil)
		return
	}
	dismissed, err := a.store.DismissInviteForUser(r.PathValue("id"), account.Login)
	if err != nil {
		slog.Error("invite.dismiss", "err", err)
		writeAPIError(w, http.StatusInternalServerError, "internal", "internal server error", nil, nil)
		return
	}
	if !dismissed {
		writeAPIError(w, http.StatusNotFound, "not_found", "Приглашение не найдено", nil, nil)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
