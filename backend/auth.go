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

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const postColumns = "SELECT id, category id, title, body, image_url FROM posts where user_id = $1 ORDER BY time_created DESC"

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
	//whats stored is the encrypted version of the cookie thats been converted to string
	sessionid := sha256.Sum256([]byte(cookie))
	hash := hex.EncodeToString(sessionid[:])
	_, err = pool.Exec(ctx, "INSERT into sessions(id,user_id,expires_at) VALUES ($1,$2,now() + interval '30 minutes')", hash, userid)
	if err != nil {
		log.Println("cant store info in sessions table")
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	//whats sent back to the frontend is the unencrypted cookie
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

func ShowUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	cookie, err := r.Cookie("session_id")
	if err != nil {
		log.Println("no cookie found", err)
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		return
	}
	userid, err := SessionIdCheck(ctx, cookie.Value)
	//unauthorised if cookie expired, else internal server error since either supabase down or query took too long
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Println(err)
			http.Error(w, "expired cookie", http.StatusUnauthorized)
			return
		}
		//either supabase down or took too long for the query
		log.Println(err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return

	}
	//now that we have the user id, take that and pull the posts from the posts table in time descending order
	rows, err := pool.Query(ctx, postColumns, userid)
	if err != nil {
		log.Println("database crashed pulling posts out", err)
		http.Error(w, "something crashed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	posts := []PostToBeSentToFrontend{}
	for rows.Next() {
		var p PostToBeSentToFrontend
		err = rows.Scan(&p.ID, &p.Category_id, &p.Title, &p.Content, &p.Image_url)
		if err != nil {
			log.Println("error taking posts from rows and scanning into struct", err)
			http.Error(w, "gathering posts crashed", http.StatusInternalServerError)
			return
		}
		posts = append(posts, p)
	}
	//check if the scanning stopped midway
	if rows.Err() != nil {
		log.Println("pulling posts broke halfway", rows.Err())
		http.Error(w, "gathering posts crashed", http.StatusInternalServerError)
		return
	}
	//turn posts into json
	payload, err := json.Marshal(posts)
	if err != nil {
		log.Println("something went wrong encoding posts to json", err)
		http.Error(w, "something broke", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	//w.Write only breaks if the client disconnects before the reply gets sent to the frontend
	_, err = w.Write(payload)
	if err != nil {
		log.Println("something happend writing the reply for posts back to the frontend in auth.go")
	}

}

func Logout(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	cookie, err := r.Cookie("session_id")
	if err != nil {
		log.Println("no cookie found", err)
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		return
	}
	sessionid := sha256.Sum256([]byte(cookie.Value))
	hash := hex.EncodeToString(sessionid[:])
	//take the cookie, delete the row from sessions
	tag, err := pool.Exec(ctx, "DELETE from sessions where id = $1", hash)
	if err != nil {
		log.Println("something crashed deleting a row", err)
		http.Error(w, "logout failed", http.StatusInternalServerError)
		return
	}
	if tag.RowsAffected() == 0 {
		log.Println("cant find a row to delete, already logged out", err)
		http.Error(w, "logout failed", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
}
