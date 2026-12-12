package handlers

import (
	"database/sql"
	"forum/models"
	"net/http"
	"strconv"
	"strings"
)

func CreateCommentHandler(db *sql.DB) http.HandlerFunc {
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

		content := strings.TrimSpace(r.FormValue("content"))
		if content == "" {
		http.Redirect(w, r, "/post?id="+strconv.Itoa(postID)+"&message=Comment+cannot+be+empty", http.StatusSeeOther)
		return
}

		_, err = models.GetPostByID(db, postID)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		err = models.CreateComment(db, postID, userID, content)
		if err != nil {
			http.Error(w, "Could not create comment", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/post?id="+strconv.Itoa(postID), http.StatusSeeOther)
	}
}
func EditCommentHandler(db *sql.DB) http.HandlerFunc {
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

		commentID, err := strconv.Atoi(r.FormValue("comment_id"))
		if err != nil || commentID <= 0 {
			http.Error(w, "Invalid comment ID", http.StatusBadRequest)
			return
		}
		
		var postID int
		err = db.QueryRow(
			"SELECT post_id FROM comments WHERE id = ? AND user_id = ?",
			commentID, userID,
		).Scan(&postID)

		if err != nil {
			http.Error(w, "Comment not found or unauthorized", http.StatusNotFound)
			return
		}
		content := strings.TrimSpace(r.FormValue("content"))
		if content == "" {
			http.Redirect(w, r, "/post?id="+strconv.Itoa(postID)+"&message=Comment+cannot+be+empty", http.StatusSeeOther)
			return
		}


		err = models.UpdateComment(db, commentID, userID, content)
		if err != nil {
			http.Error(w, "Could not update comment", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/post?id="+strconv.Itoa(postID), http.StatusSeeOther)
	}
}
func DeleteCommentHandler(db *sql.DB) http.HandlerFunc {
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

		commentID, err := strconv.Atoi(r.FormValue("comment_id"))
		if err != nil || commentID <= 0 {
			http.Error(w, "Invalid comment ID", http.StatusBadRequest)
			return
		}

		var postID int
		err = db.QueryRow(
			"SELECT post_id FROM comments WHERE id = ? AND user_id = ?",
			commentID, userID,
		).Scan(&postID)

		if err != nil {
			http.Error(w, "Comment not found or unauthorized", http.StatusNotFound)
			return
		}

		err = models.DeleteComment(db, commentID, userID)
		if err != nil {
			http.Error(w, "Could not delete comment", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/post?id="+strconv.Itoa(postID), http.StatusSeeOther)
	}
}
