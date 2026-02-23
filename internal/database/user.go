package database

import (
	"forum/internal/models"
)

// CreateUser INSERT query - registers a new user.
func CreateUser(email, username, passwordHash string) (int64, error) {
	res, err := DB.Exec(
		"INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)",
		email, username, passwordHash,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UserByEmail SELECT - get user by email.
func UserByEmail(email string) (*models.User, error) {
	var u models.User
	err := DB.QueryRow(
		"SELECT id, email, username, password_hash, created_at FROM users WHERE email = ?",
		email,
	).Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// UserByID SELECT - get user by id.
func UserByID(id int) (*models.User, error) {
	var u models.User
	err := DB.QueryRow(
		"SELECT id, email, username, password_hash, created_at FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// EmailExists returns true if email is taken.
func EmailExists(email string) (bool, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", email).Scan(&n)
	return n > 0, err
}

// UsernameExists returns true if username is taken.
func UsernameExists(username string) (bool, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&n)
	return n > 0, err
}
