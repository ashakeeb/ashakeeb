package models

import "database/sql"

type Comment struct {
	ID       int
	PostID   int
	UserID   int
	Username string
	Content  string
	Likes    int
	Dislikes int
}

func CreateComment(db *sql.DB, postID, userID int, content string) error {
	query := `
        INSERT INTO comments (post_id, user_id, content)
        VALUES (?, ?, ?)
    `

	_, err := db.Exec(query, postID, userID, content)

	return err
}
func GetComments(db *sql.DB, postID int) ([]Comment, error) {
	query := `
		SELECT
		comments.id,
		comments.post_id,
		comments.user_id,
		users.username,
		comments.content,
		COALESCE(SUM(CASE WHEN comment_votes.vote = 1 THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN comment_votes.vote = -1 THEN 1 ELSE 0 END), 0)
	FROM comments
	LEFT JOIN users ON comments.user_id = users.id
	LEFT JOIN comment_votes ON comments.id = comment_votes.comment_id
	WHERE comments.post_id = ?
	GROUP BY comments.id
	ORDER BY comments.created_at ASC
	`

	rows, err := db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment

	for rows.Next() {
		var comment Comment

		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.UserID,
			&comment.Username,
			&comment.Content,
			&comment.Likes,
			&comment.Dislikes,
		)
		if err != nil {
			return nil, err
		}

		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}
func UpdateComment(db *sql.DB, commentID, userID int, content string) error {
	query := `
		UPDATE comments
		SET content = ?
		WHERE id = ? AND user_id = ?
	`

	_, err := db.Exec(query, content, commentID, userID)
	return err
}
func DeleteComment(db *sql.DB, commentID, userID int) error {
	query := `
		DELETE FROM comments
		WHERE id = ? AND user_id = ?
	`

	_, err := db.Exec(query, commentID, userID)
	return err
}
