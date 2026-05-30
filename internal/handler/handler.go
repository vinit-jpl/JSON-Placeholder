package handler

import (
	"encoding/json"
	"json-placeholder-practice/internal/config"
	"json-placeholder-practice/internal/service"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func GetAllPostsHandler(w http.ResponseWriter, r *http.Request, cfg *config.Config) {

	posts, err := service.GetAllPosts(cfg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(posts); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func GetPostByIDHandler(w http.ResponseWriter, r *http.Request, cfg *config.Config) {

	vars := mux.Vars(r)
	postID := vars["id"]

	id, err := strconv.Atoi(postID)

	if err != nil {
		http.Error(w, "Invalid ID format: must be an integer", http.StatusBadRequest)
		return
	}

	post, err := service.GetPostByIDWithComments(cfg, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(post); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
