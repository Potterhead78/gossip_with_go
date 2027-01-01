package handler

import (
	"net/http"
)

func (a *API) comments(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	items, err := a.forum.Comments(r.Context(), int(id), UserSession(r).UserID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, items)
}
func (a *API) createComment(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	var input CommentInput
	if !decode(w, r, &input) {
		return
	}

	item, err := a.forum.CreateComment(r.Context(), UserSession(r).UserID, int(id), *input.body, input.parentID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, item)
}
func (a *API) updateComment(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	var input CommentUpdate
	if !decode(w, r, &input) {
		return
	}

	item, err := a.forum.UpdateComment(r.Context(), UserSession(r).UserID, int(id), *input.body)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, item)
}
func (a *API) deleteComment(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	err := a.forum.DeleteComment(r.Context(), UserSession(r).UserID, int(id))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(204)
}
