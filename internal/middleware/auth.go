package middleware

import (
	"forum/internal/database"
	"net/http"
)

// ContextKey type for request context.
type ContextKey string

const UserIDKey ContextKey = "user_id"

// RequireAuth wraps a handler and returns 401 if not logged in.
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session")
		if err != nil || c.Value == "" {
			http.Error(w, "You must be logged in to do this", http.StatusUnauthorized)
			return
		}
		sess, err := database.SessionByID(c.Value)
		if err != nil || sess == nil {
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "", MaxAge: -1, Path: "/"})
			http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
			return
		}
		ctx := r.Context()
		// Store user id in context for handlers (optional; we can also look up from session in each handler)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// UserIDFromRequest returns the logged-in user ID from session cookie, or 0.
func UserIDFromRequest(r *http.Request) int {
	c, err := r.Cookie("session")
	if err != nil || c.Value == "" {
		return 0
	}
	sess, err := database.SessionByID(c.Value)
	if err != nil || sess == nil {
		return 0
	}
	return sess.UserID
}
