package handler

import (
	"net/http"
)

func (a *API) votePost(w http.ResponseWriter, r *http.Request)    { a.vote(w, r, false) }
func (a *API) voteComment(w http.ResponseWriter, r *http.Request) { a.vote(w, r, true) }

func (a *API) vote(w http.ResponseWriter, r *http.Request, comment bool) {
	id := getPathID(w, r)
	if id < 1 {
		return
	}

	remove := r.Method == http.MethodDelete
	var input VoteInput
	if !remove && !decode(w, r, &input) {
		return
	}

	var err error
	userID := UserSession(r).UserID

	if comment {
		err = a.forum.VoteComment(r.Context(), userID, id, input.value, remove)
	} else {
		err = a.forum.VotePost(r.Context(), userID, id, input.value, remove)
	}

	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(204)
}
