package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"strconv"

	"forum/models"
)

func ProfileHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		userID, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil || userID <= 0 {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}

		user, err := models.GetUserByID(db, userID)
		if err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		posts, err := models.GetPostsByUserID(db, userID)
		if err != nil {
			http.Error(w, "Could not retrieve user posts", http.StatusInternalServerError)
			return
		}

		data := struct {
			User  models.User
			Posts []models.Post
		}{
			User:  user,
			Posts: posts,
		}

		tmpl, err := template.ParseFiles("templates/profile.html")
		if err != nil {
			http.Error(w, "Could not load profile template", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Could not display profile", http.StatusInternalServerError)
			return
		}
	}
}
