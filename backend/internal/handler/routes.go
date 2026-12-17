package handler

import (
	"log"
	"net/http"

	"naveena/gossip_with_go/internal/service"

	"github.com/gorilla/mux"
)

type API struct {
	auth  *service.Auth
	forum *service.Forum
}

func (a *API) todo(w http.ResponseWriter, r *http.Request) {}

func main(auth *service.Auth, forum *service.Forum) {
	api := &API{auth, forum}

	router := mux.NewRouter().StrictSlash(true)
	router.HandleFunc("/register", api.register).Methods("POST")
	router.HandleFunc("/login", api.login).Methods("POST")
	router.HandleFunc("/logout", api.logout).Methods("POST")
	router.HandleFunc("/profile", api.profile).Methods("GET")

	router.HandleFunc("/topics", api.todo).Methods("GET")
	router.HandleFunc("/topics", api.todo).Methods("POST")
	router.HandleFunc("/topics/{id}", api.todo).Methods("GET")
	router.HandleFunc("/topics/{id}", api.todo).Methods("PATCH", "DELETE")

	router.HandleFunc("/topics/{id}/posts", api.todo).Methods("GET")
	router.HandleFunc("/topics/{id}/posts", api.todo).Methods("POST")

	router.HandleFunc("/posts", api.todo).Methods("GET")
	router.HandleFunc("/posts/{id}", api.todo).Methods("GET")
	router.HandleFunc("/posts/{id}", api.todo).Methods("PATCH", "DELETE")

	router.HandleFunc("/posts/{id}/comments", api.todo).Methods("GET")
	router.HandleFunc("/posts/{id}/comments", api.todo).Methods("POST")

	router.HandleFunc("/comments/{id}", api.todo).Methods("PATCH", "DELETE")
	router.HandleFunc("/posts/{id}/vote", api.todo).Methods("PATCH", "DELETE")
	router.HandleFunc("/comments/{id}/vote", api.todo).Methods("PATCH", "DELETE")

	log.Fatal(http.ListenAndServe(":10000", router))
}
