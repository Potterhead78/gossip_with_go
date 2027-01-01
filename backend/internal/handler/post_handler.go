package handler

import (
	"net/http"
)

func (a *API) posts(w http.ResponseWriter, r *http.Request) {
	topicID := 0
	if r.PathValue("id") != "" {
		topicID = getPathID(w, r)
		if topicID < 1 {
			return
		}
	}

	items, err := a.forum.Posts(r.Context(), UserSession(r).UserID, topicID, 100, 0)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, items)
}
func (a *API) post(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	item, err := a.forum.Post(r.Context(), id, UserSession(r).UserID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, 200, item)
}
func (a *API) createPost(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	var input PostInput
	if !decode(w, r, &input) {
		return
	}

	item, err := a.forum.CreatePost(r.Context(), UserSession(r).UserID, id, input.title, input.body)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, 201, item)
}
func (a *API) updatePost(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}
	var input PostInput
	if !decode(w, r, &input) {
		return
	}

	item, err := a.forum.UpdatePost(r.Context(), UserSession(r).UserID, id, &input.title, &input.body)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, 200, item)
}
func (a *API) deletePost(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	err := a.forum.DeletePost(r.Context(), UserSession(r).UserID, id)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(204)
}
