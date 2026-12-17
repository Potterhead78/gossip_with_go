package handler

import (
	"net/http"
	"time"

	"naveena/gossip_with_go/internal/model"
)

type credentials struct {
	Username string
	Password string
}

type session struct{}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "Invalid request method"})
		return
	}

	var input credentials
	if !decode(w, r, &input) {
		return
	}
	u, err := a.auth.Register(r.Context(), input.Username, input.Password)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, u)
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !decode(w, r, &input) {
		return
	}
	u, token, expires, err := a.auth.Login(r.Context(), input.Username, input.Password)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	cookie := http.Cookie{
		Name:     "exampleCookie",
		Value:    token,
		Path:     "/",
		MaxAge:   int(time.Until(expires).Seconds()),
		Expires:  expires,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, &cookie)
	writeJSON(w, 200, u)
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	fields, ok := r.Context().Value(session{}).(model.UserSession)
	if !ok {
		fields = model.UserSession{}
	}

	err := a.auth.Logout(r.Context(), fields)
	if err != nil {
		writeJSON(w, 500, err)
		return
	}

	cookie := http.Cookie{
		Name:     "exampleCookie",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, &cookie)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) profile(w http.ResponseWriter, r *http.Request) {
	fields, ok := r.Context().Value(session{}).(model.UserSession)
	if !ok {
		fields = model.UserSession{}
	}

	u, err := a.auth.CurrentUser(r.Context(), fields.UserID)
	if err != nil {
		writeJSON(w, 500, err)
		return
	}

	writeJSON(w, 200, u)
}
