package handler

import (
	"log"
	"net/http"

	"naveena/gossip_with_go/internal/service"

	"github.com/gorilla/mux"
)

func (a *API) todo(w http.ResponseWriter, r *http.Request) {}

func main(auth *service.Auth, forum *service.Forum) {
	api := &API{auth, forum}

	router := mux.NewRouter().StrictSlash(true)
	router.HandleFunc("/register", api.register).Methods("POST")
	router.HandleFunc("/login", api.login).Methods("POST")
	router.HandleFunc("/logout", api.logout).Methods("POST")
	router.HandleFunc("/profile", api.profile).Methods("GET")

	router.HandleFunc("/topics", api.topics).Methods("GET")
	router.HandleFunc("/topics", Authenticate(auth, api.createTopic)).Methods("POST")
	router.HandleFunc("/topics/{id}", api.topicById).Methods("GET")
	router.HandleFunc("/topics/{id}", Authenticate(auth, api.updateTopic)).Methods("PATCH")
	router.HandleFunc("/topics/{id}", Authenticate(auth, api.deleteTopic)).Methods("DELETE")

	router.HandleFunc("/topics/{id}/posts", api.todo).Methods("GET")
	router.HandleFunc("/topics/{id}/posts", Authenticate(auth, api.todo)).Methods("POST")

	router.HandleFunc("/posts", api.todo).Methods("GET")
	router.HandleFunc("/posts/{id}", api.todo).Methods("GET")
	router.HandleFunc("/posts/{id}", Authenticate(auth, api.todo)).Methods("PATCH")
	router.HandleFunc("/posts/{id}", Authenticate(auth, api.todo)).Methods("DELETE")

	router.HandleFunc("/posts/{id}/comments", api.todo).Methods("GET")
	router.HandleFunc("/posts/{id}/comments", Authenticate(auth, api.todo)).Methods("POST")

	router.HandleFunc("/comments/{id}", Authenticate(auth, api.todo)).Methods("PATCH")
	router.HandleFunc("/comments/{id}", Authenticate(auth, api.todo)).Methods("DELETE")
	router.HandleFunc("/posts/{id}/vote", Authenticate(auth, api.todo)).Methods("POST")
	router.HandleFunc("/posts/{id}/vote", Authenticate(auth, api.todo)).Methods("DELETE")
	router.HandleFunc("/comments/{id}/vote", Authenticate(auth, api.todo)).Methods("POST")
	router.HandleFunc("/comments/{id}/vote", Authenticate(auth, api.todo)).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":10000", router))
}
