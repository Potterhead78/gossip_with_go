package handler

import (
	"net/http"
)

func (a *API) topics(w http.ResponseWriter, r *http.Request) {
	items, err := a.forum.Topics(r.Context(), 100, 0)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, items)
}
func (a *API) topicById(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	item, err := a.forum.Topic(r.Context(), int(id))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, item)
}
func (a *API) createTopic(w http.ResponseWriter, r *http.Request) {
	var input TopicInput
	if !decode(w, r, &input) {
		return
	}
	item, err := a.forum.CreateTopic(r.Context(), UserSession(r).UserID, *input.name, *input.description)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, item)
}
func (a *API) updateTopic(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	var input TopicInput
	if !decode(w, r, &input) {
		return
	}
	item, err := a.forum.UpdateTopic(r.Context(), UserSession(r).UserID, int(id), input.name, input.description)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, item)
}
func (a *API) deleteTopic(w http.ResponseWriter, r *http.Request) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	err := a.forum.DeleteTopic(r.Context(), UserSession(r).UserID, int(id))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(200)
}
