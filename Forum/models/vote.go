package models

import "database/sql"

func VoteOnPost(db *sql.DB, postID, userID, vote int) error {
	query := `
		INSERT INTO votes (post_id, user_id, vote)
		VALUES (?, ?, ?)
		ON CONFLICT(post_id, user_id)
		DO UPDATE SET vote = excluded.vote
	`

	_, err := db.Exec(query, postID, userID, vote)
	return err
}
func GetPostVotes(db *sql.DB, postID int) (int, int, error) {
	var likes int
	var dislikes int

	query := `
		SELECT
			COALESCE(SUM(CASE WHEN vote = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN vote = -1 THEN 1 ELSE 0 END), 0)
		FROM votes
		WHERE post_id = ?
	`

	err := db.QueryRow(query, postID).Scan(&likes, &dislikes)

	return likes, dislikes, err
}
func VoteOnComment(db *sql.DB, commentID, userID, vote int) error {
	query := `
		INSERT INTO comment_votes (comment_id, user_id, vote)
		VALUES (?, ?, ?)
		ON CONFLICT(comment_id, user_id)
		DO UPDATE SET vote = excluded.vote
	`

	_, err := db.Exec(query, commentID, userID, vote)
	return err
}
