package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"naveena/gossip_with_go/internal/model"
	"naveena/gossip_with_go/internal/service"
)

type API struct {
	auth  *service.Auth
	forum *service.Forum
}

type session struct{}

type TopicInput struct {
	name        *string
	description *string
}

type CommentInput struct {
	body     *string
	parentID *int
}

type CommentUpdate struct {
	body *string
}

type PostInput struct {
	title string
	body  string
}

type VoteInput struct {
	value int
}

const cookieName = "gossipCookie"

func UserSession(r *http.Request) model.UserSession {
	fields, ok := r.Context().Value(session{}).(model.UserSession)
	if !ok {
		return model.UserSession{}
	}
	return fields
}

func Authenticate(auth *service.Auth, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if UserSession(r).UserID == 0 {
			writeJSON(w, 401, "Please log in to continue.")
			return
		}
		cookie, err := r.Cookie(cookieName)
		if err != nil {
			err = auth.Authenticate(r.Context(), cookie.Value)
			if err != nil {
				writeJSON(w, 401, "Please log in to continue.")
				return
			}
		}
		next(w, r)
	}
}

func getPathID(w http.ResponseWriter, r *http.Request) int {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return 0
	}
	if id < 1 {
		writeJSON(w, 500, map[string]string{"error": "ID must be a positive integer."})
		return 0
	}

	return int(id)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(value)
	if err != nil {
		slog.Error("Error: writing JSON", "error", err)
	}
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 128*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(target)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "Invalid JSON, unsupported fields, or request body too large."})
		return false
	}

	return true
}
