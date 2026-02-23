package handlers

import (
	"bytes"
	"forum/internal/database"
	"forum/internal/middleware"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

var mainTemplates *template.Template

func init() {
	var err error
	mainTemplates, err = template.New("").ParseGlob("templates/*.html")
	if err != nil {
		panic(err)
	}
}

// renderPage renders the named template into data["Body"] and executes layout.
func renderPage(w http.ResponseWriter, data map[string]interface{}, pageName string) {
	var buf bytes.Buffer
	if err := mainTemplates.ExecuteTemplate(&buf, pageName, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	data["Body"] = template.HTML(buf.String())
	if err := mainTemplates.ExecuteTemplate(w, "layout.html", data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// Home shows post list with optional filter.
func Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	filter := r.URL.Query().Get("filter")
	filterID := 0
	if filter == "category" {
		filterID, _ = strconv.Atoi(r.URL.Query().Get("id"))
	}
	if (filter == "created" || filter == "liked") && userID == 0 {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	posts, err := database.PostsFiltered(filter, filterID, userID)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	categories, _ := database.AllCategories()

	data := map[string]interface{}{
		"LoggedIn":   userID != 0,
		"Posts":      posts,
		"Categories": categories,
		"Filter":     filter,
		"FilterID":   filterID,
	}
	renderPage(w, data, "index")
}

// ViewPost shows one post and its comments.
func ViewPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/post/")
	id, err := strconv.Atoi(strings.TrimSuffix(path, "/"))
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	userID := middleware.UserIDFromRequest(r)

	post, err := database.PostByID(id, userID)
	if err != nil || post == nil {
		http.NotFound(w, r)
		return
	}
	comments, _ := database.CommentsByPostID(id, userID)
	categories, _ := database.AllCategories()

	data := map[string]interface{}{
		"LoggedIn":   userID != 0,
		"Post":       post,
		"Comments":   comments,
		"Categories": categories,
	}
	renderPage(w, data, "post.html")
}

// NewPostForm shows create post form (auth required).
func NewPostForm(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/post/new" || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	if middleware.UserIDFromRequest(r) == 0 {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	categories, _ := database.AllCategories()
	renderPage(w, map[string]interface{}{
		"LoggedIn": true, "Categories": categories,
	}, "newpost.html")
}

// CreatePost creates a post (auth required).
func CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/post/new" || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	if userID == 0 {
		http.Redirect(w, r, "/login", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	if title == "" || content == "" {
		http.Error(w, "Title and content are required", http.StatusBadRequest)
		return
	}
	var categoryIDs []int
	for _, s := range r.Form["categories"] {
		id, _ := strconv.Atoi(s)
		if id > 0 {
			categoryIDs = append(categoryIDs, id)
		}
	}

	postID, err := database.CreatePost(userID, title, content, categoryIDs)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/post/"+strconv.Itoa(int(postID)), http.StatusFound)
}

// AddComment adds a comment (auth required).
func AddComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	if userID == 0 {
		http.Error(w, "You must be logged in to comment", http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/post/")
	path = strings.TrimSuffix(path, "/comment")
	postID, err := strconv.Atoi(path)
	if err != nil || postID <= 0 {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		http.Error(w, "Comment cannot be empty", http.StatusBadRequest)
		return
	}

	_, err = database.CreateComment(postID, userID, content)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusFound)
}

// PostLike sets like or dislike on a post (auth required).
func PostLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	if userID == 0 {
		http.Error(w, "You must be logged in to like", http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/post/")
	path = strings.TrimSuffix(path, "/like")
	path = strings.TrimSuffix(path, "/dislike")
	postID, err := strconv.Atoi(path)
	if err != nil || postID <= 0 {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	value := 1
	if strings.HasSuffix(r.URL.Path, "/dislike") {
		value = -1
	}
	if err := database.SetPostLike(userID, postID, value); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	ref := r.Header.Get("Referer")
	if ref == "" {
		ref = "/"
	}
	http.Redirect(w, r, ref, http.StatusFound)
}

// CommentLike sets like or dislike on a comment (auth required).
func CommentLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	if userID == 0 {
		http.Error(w, "You must be logged in to like", http.StatusUnauthorized)
		return
	}
	// URL: /comment/:id/like or /comment/:id/dislike
	path := strings.TrimPrefix(r.URL.Path, "/comment/")
	path = strings.TrimSuffix(path, "/like")
	path = strings.TrimSuffix(path, "/dislike")
	commentID, err := strconv.Atoi(path)
	if err != nil || commentID <= 0 {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	value := 1
	if strings.HasSuffix(r.URL.Path, "/dislike") {
		value = -1
	}
	if err := database.SetCommentLike(userID, commentID, value); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	ref := r.Header.Get("Referer")
	if ref == "" {
		ref = "/"
	}
	http.Redirect(w, r, ref, http.StatusFound)
}
