package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func SessionIdCheck(ctx context.Context, session_id string) (user_id int64, err error) {
	var id int64
	temp1 := sha256.Sum256([]byte(session_id))
	temp2 := hex.EncodeToString(temp1[:])
	fault := pool.QueryRow(ctx, "SELECT user_id from sessions WHERE id = $1 AND expires_at > now()", temp2).Scan(&id)
	if fault != nil {
		return 0, errors.New("Session id is expired")
	}
	return id, nil
}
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

func SignUp(w http.ResponseWriter, r *http.Request) {
	var user User
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		log.Println("Error with request to signup", err)
		http.Error(w, "error with signup request", http.StatusBadRequest)
		return
	}

	//check if the input is valid, no empty name or pw will be accepted
	if strings.Trim(user.Username, "") == "" || user.Password == "" {
		log.Println("empty username or pw", err)
		http.Error(w, "empty username or pw", http.StatusUnauthorized)
		return
	}
	//check for minimum password length of 4
	if len(user.Password) < 4 {
		log.Println("password too short", err)
		http.Error(w, "password too short", http.StatusUnauthorized)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Given password is too long to encrypt", err)
		http.Error(w, "password too long at signup", http.StatusBadRequest)
		return
	}
	//insert the hashed password in user
	user.HashedPassword = hash
	//now insert the details into supabase table
	_, err = pool.Exec(ctx, "INSERT into users (username ,password_hash) VALUES ($1,$2)", user.Username, user.HashedPassword)
	if err != nil {
		log.Println("error inserting info into users table on signup", err)
		http.Error(w, "backend error with signup", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func Login(w http.ResponseWriter, r *http.Request) {
	var user User
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		log.Println("error in parsing login request:", err)
		http.Error(w, "error in parsing login request", http.StatusBadRequest)
		return
	}
	//first perform a password check

	//pull the stored pw from the database
	var pw []byte
	var userid int64
	err = pool.QueryRow(ctx, "SELECT password_hash, id FROM users WHERE username = $1", user.Username).Scan(&pw, &userid)
	if err != nil {
		log.Println("user doesnt exist", err)
		http.Error(w, "user doesnt exist", http.StatusUnauthorized)
		return
	}
	err = bcrypt.CompareHashAndPassword(pw, []byte(user.Password))
	if err != nil {
		log.Println("wrong password enterd")
		http.Error(w, "wrong password entered", http.StatusUnauthorized)
		return
	}
	// generate a cookie
	cookie := rand.Text()
	sessionid := sha256.Sum256([]byte(cookie))
	hash := hex.EncodeToString(sessionid[:])
	_, err = pool.Exec(ctx, "INSERT into sessions(id,user_id,expires_at) VALUES ($1,$2,now() + interval '30 minutes')", hash, userid)
	if err != nil {
		log.Println("cant store info in sessions table")
		http.Error(w, "cant store info in sessions table", http.StatusInternalServerError)
		return
	}
	cookie2 := &http.Cookie{
		Name:     "session_id",
		Value:    cookie,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, cookie2)
	w.WriteHeader(http.StatusOK)
}
