package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func NewPost(w http.ResponseWriter, r *http.Request) {
	var post Post
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, "invalid post", http.StatusBadRequest)
		return
	}
	err = pool.QueryRow(ctx, "INSERT into posts (category_id, user_id, title, body, image_url) VALUES ($1,$2,$3,$4,$5) RETURNING id", post.Category_id, post.User_id, post.Title, post.Content, post.Image_url).Scan(&post.ID)
	if err != nil {
		log.Println("insert post:", err)
		http.Error(w, "cant insert post", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}

func SignUp(w http.ResponseWriter, r *http.Request) {

}
