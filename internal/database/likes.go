package database

// SetPostLike INSERT OR REPLACE - like (1) or dislike (-1); one row per user per post.
func SetPostLike(userID, postID int, value int) error {
	_, err := DB.Exec(
		"INSERT OR REPLACE INTO post_likes (user_id, post_id, value) VALUES (?, ?, ?)",
		userID, postID, value,
	)
	return err
}

// SetCommentLike INSERT OR REPLACE - like or dislike for comment.
func SetCommentLike(userID, commentID int, value int) error {
	_, err := DB.Exec(
		"INSERT OR REPLACE INTO comment_likes (user_id, comment_id, value) VALUES (?, ?, ?)",
		userID, commentID, value,
	)
	return err
}
