package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/auth"
)

const sessionCookieName = "session_token"

func (a *API) registerHandler(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "bad_request", "Некорректное тело запроса", nil, nil)
		return
	}

	u, token, err := a.auth.Register(req.Username, req.Password, req.Name)
	if err != nil {
		if errors.Is(err, auth.ErrUserExists) {
			writeAPIError(w, http.StatusConflict, "user_exists", err.Error(), nil, nil)
			return
		}
		writeAPIError(w, http.StatusBadRequest, "bad_request", err.Error(), nil, nil)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.cfg.CookieSecure,
		MaxAge:   86400 * 30,
	})

	writeJSON(w, http.StatusCreated, userDTO{
		ID:       u.ID,
		Username: u.Username,
		Name:     u.Name,
	})
}

func (a *API) loginHandler(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "bad_request", "Некорректное тело запроса", nil, nil)
		return
	}

	u, token, err := a.auth.Login(req.Username, req.Password)
	if err != nil {
		writeAPIError(w, http.StatusUnauthorized, "invalid_credentials", "Неверный логин или пароль", nil, nil)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.cfg.CookieSecure,
		MaxAge:   86400 * 30,
	})

	writeJSON(w, http.StatusOK, userDTO{
		ID:       u.ID,
		Username: u.Username,
		Name:     u.Name,
	})
}

func (a *API) meHandler(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c.Value == "" {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Не авторизован", nil, nil)
		return
	}

	u, ok := a.auth.GetByToken(c.Value)
	if !ok {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Сессия недействительна", nil, nil)
		return
	}

	writeJSON(w, http.StatusOK, userDTO{
		ID:       u.ID,
		Username: u.Username,
		Name:     u.Name,
	})
}

func (a *API) logoutHandler(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(0, 0),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listUsersHandler(w http.ResponseWriter, r *http.Request) {
	users := a.auth.ListUsers()
	dtos := make([]userDTO, 0, len(users))
	roomCode := r.URL.Query().Get("roomCode")
	for _, u := range users {
		status := "available"
		if a.mgr.IsUserBusyInOtherRoom(u.Username, roomCode) {
			status = "in_other_room"
		}
		dtos = append(dtos, userDTO{
			ID:       u.ID,
			Username: u.Username,
			Name:     u.Name,
			Status:   status,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": dtos})
}

func (a *API) getPendingInvitesHandler(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c.Value == "" {
		writeJSON(w, http.StatusOK, map[string]any{"invites": []any{}})
		return
	}
	u, ok := a.auth.GetByToken(c.Value)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"invites": []any{}})
		return
	}
	invites, err := a.auth.Store().GetPendingInvites(u.Username)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"invites": []any{}})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"invites": invites})
}


