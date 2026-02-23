package database

import (
	"forum/internal/models"
	"time"
)

// CreatePost INSERT - creates a post and links categories.
func CreatePost(userID int, title, content string, categoryIDs []int) (int64, error) {
	res, err := DB.Exec(
		"INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)",
		userID, title, content,
	)
	if err != nil {
		return 0, err
	}
	postID, _ := res.LastInsertId()
	for _, cid := range categoryIDs {
		_, _ = DB.Exec("INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)", postID, cid)
	}
	return postID, nil
}

// AllCategories SELECT - list categories.
func AllCategories() ([]models.Category, error) {
	rows, err := DB.Query("SELECT id, name FROM categories ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// PostsFiltered SELECT - posts with optional filter (category, created by user, liked by user).
func PostsFiltered(filter string, filterID, currentUserID int) ([]models.Post, error) {
	var query string
	var args []interface{}
	switch filter {
	case "category":
		query = `SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
			FROM posts p
			JOIN users u ON p.user_id = u.id
			JOIN post_categories pc ON pc.post_id = p.id
			WHERE pc.category_id = ?
			ORDER BY p.created_at DESC`
		args = []interface{}{filterID}
	case "created":
		query = `SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
			FROM posts p
			JOIN users u ON p.user_id = u.id
			WHERE p.user_id = ?
			ORDER BY p.created_at DESC`
		args = []interface{}{currentUserID}
	case "liked":
		query = `SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
			FROM posts p
			JOIN users u ON p.user_id = u.id
			JOIN post_likes pl ON pl.post_id = p.id AND pl.user_id = ? AND pl.value = 1
			ORDER BY p.created_at DESC`
		args = []interface{}{currentUserID}
	default:
		query = `SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
			FROM posts p
			JOIN users u ON p.user_id = u.id
			ORDER BY p.created_at DESC`
		args = nil
	}
	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Post
	for rows.Next() {
		var p models.Post
		var t string
		if err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &t); err != nil {
			return nil, err
		}
		p.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", t)
		p.Categories, _ = PostCategories(p.ID)
		p.Likes, p.Dislikes, _ = PostLikeCounts(p.ID)
		if currentUserID > 0 {
			p.UserVote, _ = UserPostVote(currentUserID, p.ID)
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// PostByID SELECT - single post by id.
func PostByID(id int, currentUserID int) (*models.Post, error) {
	var p models.Post
	var t string
	err := DB.QueryRow(`
		SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?
	`, id).Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &t)
	if err != nil {
		return nil, err
	}
	p.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", t)
	p.Categories, _ = PostCategories(p.ID)
	p.Likes, p.Dislikes, _ = PostLikeCounts(p.ID)
	if currentUserID > 0 {
		p.UserVote, _ = UserPostVote(currentUserID, p.ID)
	}
	return &p, nil
}

// PostCategories SELECT - categories for a post.
func PostCategories(postID int) ([]models.Category, error) {
	rows, err := DB.Query(
		"SELECT c.id, c.name FROM categories c JOIN post_categories pc ON pc.category_id = c.id WHERE pc.post_id = ?",
		postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// PostLikeCounts returns likes and dislikes for a post.
func PostLikeCounts(postID int) (likes, dislikes int, err error) {
	_ = DB.QueryRow("SELECT COALESCE(SUM(CASE WHEN value = 1 THEN 1 ELSE 0 END), 0), COALESCE(SUM(CASE WHEN value = -1 THEN 1 ELSE 0 END), 0) FROM post_likes WHERE post_id = ?", postID).Scan(&likes, &dislikes)
	return likes, dislikes, nil
}

// UserPostVote returns current user vote for post (1, -1, 0).
func UserPostVote(userID, postID int) (int, error) {
	var v int
	err := DB.QueryRow("SELECT value FROM post_likes WHERE user_id = ? AND post_id = ?", userID, postID).Scan(&v)
	if err != nil {
		return 0, nil
	}
	return v, nil
}
