package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"forum/models"
)

func ChangePasswordHandler(db *sql.DB) http.HandlerFunc {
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
			tmpl, err := template.ParseFiles("templates/change-password.html")
			if err != nil {
				http.Error(w, "Could not load template", http.StatusInternalServerError)
				return
			}

			data := struct {
				Message string
				Success bool
			}{
				Message: r.URL.Query().Get("message"),
				Success: r.URL.Query().Get("success") == "true",
			}

			tmpl.Execute(w, data)
			return
		}

		if r.Method == http.MethodPost {
			currentPassword := r.FormValue("current_password")
			newPassword := r.FormValue("new_password")
			confirmPassword := r.FormValue("confirm_password")

			if strings.TrimSpace(currentPassword) == "" ||
				strings.TrimSpace(newPassword) == "" ||
				strings.TrimSpace(confirmPassword) == "" {
				http.Redirect(w, r, "/profile/change-password?message="+url.QueryEscape("All fields are required"), http.StatusSeeOther)
				return
			}

			if newPassword != confirmPassword {
				http.Redirect(w, r, "/profile/change-password?message="+url.QueryEscape("New passwords do not match"), http.StatusSeeOther)
				return
			}

			if len(newPassword) < 8 {
				http.Redirect(w, r, "/profile/change-password?message="+url.QueryEscape("New password must be at least 8 characters"), http.StatusSeeOther)
				return
			}

			err := models.ChangePassword(db, userID, currentPassword, newPassword)
			if err != nil {
				http.Redirect(w, r, "/profile/change-password?message="+url.QueryEscape("Current password is incorrect or password could not be changed"), http.StatusSeeOther)
				return
			}

			http.Redirect(w, r, "/profile/change-password?message="+url.QueryEscape("Password changed successfully!")+"&success=true", http.StatusSeeOther)
		}
	}
}
