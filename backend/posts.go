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
		http.Error(w, "empty post", http.StatusBadRequest)
		return
	}
	//check if title is empty
	//use the session cookie to find the poster's user id
	cookie_received, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "no cookie found, probably not logged in", http.StatusUnauthorized)
		return
	}
	user_id, err := SessionIdCheck(ctx, cookie_received.Value)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	//insert post into table after getting user_id
	err = pool.QueryRow(ctx, "INSERT into posts (category_id, user_id, title, body, image_url) VALUES ($1,$2,$3,$4,$5) RETURNING id", post.Category_id, user_id, post.Title, post.Content, post.Image_url).Scan(&post.ID)
	if err != nil {
		log.Println("insert post:", err)
		http.Error(w, "cant insert post", http.StatusInternalServerError)
		return
	}
	post.User_id = user_id
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}
