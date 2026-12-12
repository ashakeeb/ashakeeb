package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"forum/models"
)

func CommentVoteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		session, err := Store.Get(r, "forum-session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, ok := session.Values["user_id"].(int)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		commentID, err := strconv.Atoi(r.FormValue("comment_id"))
		if err != nil {
			http.Error(w, "Invalid comment ID", http.StatusBadRequest)
			return
		}

		vote, err := strconv.Atoi(r.FormValue("vote"))
		if err != nil || (vote != 1 && vote != -1) {
			http.Error(w, "Invalid vote", http.StatusBadRequest)
			return
		}

		var postID int
		err = db.QueryRow(
			`SELECT post_id FROM comments WHERE id = ?`,
			commentID,
		).Scan(&postID)

		if err != nil {
			http.Error(w, "Comment not found", http.StatusNotFound)
			return
		}

		err = models.VoteOnComment(db, commentID, userID, vote)
		if err != nil {
			http.Error(w, "Could not save vote", http.StatusInternalServerError)
			return
		}

		http.Redirect(
			w,
			r,
			"/post?id="+strconv.Itoa(postID),
			http.StatusSeeOther,
		)
	}
}
