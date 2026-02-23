package main

import (
	"forum/internal/database"
	"forum/internal/handlers"
	"log"
	"net/http"
	"strings"
)

func main() {
	if err := database.Init(); err != nil {
		log.Fatal("database init:", err)
	}
	defer database.Close()

	mux := http.NewServeMux()

	// Static
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Auth
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.GetRegister(w, r)
		} else {
			handlers.PostRegister(w, r)
		}
	})
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.GetLogin(w, r)
		} else {
			handlers.PostLogin(w, r)
		}
	})
	mux.HandleFunc("/logout", handlers.Logout)

	// Post list
	mux.HandleFunc("/", handlers.Home)

	// New post
	mux.HandleFunc("/post/new", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.NewPostForm(w, r)
		} else {
			handlers.CreatePost(w, r)
		}
	})

	// Post: view, comment, like/dislike
	mux.HandleFunc("/post/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if (strings.HasSuffix(path, "/like") || strings.HasSuffix(path, "/dislike")) && r.Method == http.MethodPost {
			handlers.PostLike(w, r)
			return
		}
		if strings.HasSuffix(path, "/comment") && r.Method == http.MethodPost {
			handlers.AddComment(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handlers.ViewPost(w, r)
			return
		}
		http.NotFound(w, r)
	})

	// Comment like/dislike
	mux.HandleFunc("/comment/", handlers.CommentLike)

	addr := ":8080"
	log.Println("Forum server listening on", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
