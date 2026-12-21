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
	User_id     int    `json:"user_id"`
	Category_id int    `json:"category_id"`
	Image_url   string `json:"imgurl"`
}
type Comment struct {
	PostID  int    `json:"post_id"`
	Content string `json:"content"`
	User_id int    `json:"user_id"`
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
	mux.HandleFunc("POST /newpost", NewPost)
	mux.HandleFunc("POST /newsignup", SignUp)
	mux.HandleFunc("POST /login", Login)
	mux.HandleFunc("GET /listposts", Topics)
	mux.HandleFunc("GET /showuser", ShowUser)
	mux.HandleFunc("POST /edit/posts", EditPost)
	mux.HandleFunc("POST /edit/comments", EditComment)
	log.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
