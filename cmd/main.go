package main

import (
	"fmt"
	"json-placeholder-practice/internal/config"
	"json-placeholder-practice/internal/handler"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatal(err)
	}

	router := mux.NewRouter()

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome!"))
	})

	router.HandleFunc("/posts", func(w http.ResponseWriter, r *http.Request) {
		handler.GetAllPostsHandler(w, r, cfg)
	})

	router.HandleFunc("/posts/{id}", func(w http.ResponseWriter, r *http.Request) {
		handler.GetPostByIDHandler(w, r, cfg)
	})



	// start the server
	fmt.Printf("Server running on port %s\n", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))

}
