package handlers

import (
	"database/sql"
	"forum/models"
	"html/template"
	"net/http"
	"net/url"
	"strings"
)

func EditProfileHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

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

		if r.Method == http.MethodGet {
			user, err := models.GetUserByID(db, userID)
			if err != nil {
				http.Error(w, "User not found", http.StatusNotFound)
				return
			}

			tmpl, err := template.ParseFiles("templates/edit-profile.html")
			if err != nil {
				http.Error(w, "Could not load template", http.StatusInternalServerError)
				return
			}

			data := struct {
				models.User
				Message string
				Success bool
			}{
				User:    user,
				Message: r.URL.Query().Get("message"),
				Success: r.URL.Query().Get("success") == "true",
			}

			tmpl.Execute(w, data)
			return
		}

		if r.Method == http.MethodPost {
			username := strings.TrimSpace(r.FormValue("username"))
			email := strings.TrimSpace(r.FormValue("email"))

			if username == "" || email == "" {
				http.Redirect(w, r, "/profile/edit?message="+url.QueryEscape("Username and email are required"), http.StatusSeeOther)
				return
			}

			taken, err := models.IsProfileTaken(db, userID, username, email)
			if err != nil {
				http.Error(w, "Could not check profile details", http.StatusInternalServerError)
				return
			}

			if taken {
				http.Redirect(w, r, "/profile/edit?message="+url.QueryEscape("Username or email already belongs to another user"), http.StatusSeeOther)
				return
			}

			err = models.UpdateUserProfile(db, userID, username, email)
			if err != nil {
				http.Redirect(w, r, "/profile/edit?message="+url.QueryEscape("Could not update profile. Please try again."), http.StatusSeeOther)
				return
			}

			session.Values["username"] = username
			err = Store.Save(r, w, session)
			if err != nil {
				http.Error(w, "Could not save session", http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, "/profile/edit?message="+url.QueryEscape("Profile updated successfully!")+"&success=true", http.StatusSeeOther)
		}
	}
}
