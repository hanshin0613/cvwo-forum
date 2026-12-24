package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var pool *pgxpool.Pool

type Post struct {
	ID          int    `json:"postid"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	User_id     int64  `json:"user_id"`
	Category_id int    `json:"category_id"`
	Image_url   string `json:"imgurl"`
}
type PostToBeSentToFrontend struct {
	ID          int    `json:"postid"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	Category_id int    `json:"category_id"`
	Image_url   string `json:"imgurl"`
}
type Comment struct {
	PostID  int    `json:"post_id"`
	Content string `json:"content"`
	User_id int64  `json:"user_id"`
}
type User struct {
	Username       string `json:"username"`
	User_id        int64  `json:"user_id"`
	Password       string `json:"password"`
	HashedPassword []byte `json:"-"`
}

func main() {
	//loading my env file keys as variables
	err := godotenv.Load()
	if err != nil {
		log.Fatal("loading .env:", err)
	}
	//setting up a connection pool to my supabase database
	ctx := context.Background()
	database := os.Getenv("SUPABASE_URL")
	pool, err = pgxpool.New(ctx, database)
	//declaring a new router to parse and read requests
	mux := http.NewServeMux()
	//registering my routes
	//signup login logout show ownself
	mux.HandleFunc("POST /signup", SignUp) // done
	mux.HandleFunc("POST /login", Login)   // done
	mux.HandleFunc("POST /logout", Logout)
	mux.HandleFunc("GET /me", ShowUser) //done
	//posts
	mux.HandleFunc("POST /posts", NewPost)
	mux.HandleFunc("GET /posts/{id}", RetrieveAPost)
	mux.HandleFunc("PUT /posts/{id}", EditPost)
	mux.HandleFunc("GET /category/{id}/posts", ListPosts)
	mux.HandleFunc("DELETE /posts/{id}", DeletePost)
	//comments
	mux.HandleFunc("PUT /comments/{id}", EditComment)
	mux.HandleFunc("POST /posts/{id}/comments", NewComment)
	mux.HandleFunc("GET /posts/{id}/comments", ListComment)
	mux.HandleFunc("DELETE /comments/{id}", DeleteComment)
	log.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
