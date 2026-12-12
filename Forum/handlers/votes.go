package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"forum/models"
)

func VoteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		session, err := Store.Get(r, "forum-session")
		if err != nil {
			http.Error(w, "Session error", http.StatusInternalServerError)
			return
		}

		userID, ok := session.Values["user_id"].(int)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		postID, err := strconv.Atoi(r.FormValue("post_id"))
		if err != nil || postID <= 0 {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		vote, err := strconv.Atoi(r.FormValue("vote"))
		if err != nil || (vote != 1 && vote != -1) {
			http.Error(w, "Invalid vote", http.StatusBadRequest)
			return
		}

		_, err = models.GetPostByID(db, postID)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		err = models.VoteOnPost(db, postID, userID, vote)
		if err != nil {
			http.Error(w, "Could not save vote", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/post?id="+strconv.Itoa(postID), http.StatusSeeOther)
	}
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
