package handlers

import (
	"database/sql"
	"forum/models"
	"html/template"
	"log"
	"net/http"
	"net/url"
)

func ForgotPasswordHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/forgot-password.html")
			if err != nil {
				http.Error(w, "Could not load template", http.StatusInternalServerError)
				return
			}

			data := struct {
				Query string
				Error string
			}{
				Query: r.URL.Query().Get("sent"),
				Error: r.URL.Query().Get("error"),
			}

			tmpl.Execute(w, data)
			return
		}

		if r.Method == http.MethodPost {
			email := r.FormValue("email")

			var userID int

			err := db.QueryRow(
				"SELECT id FROM users WHERE email = ?",
				email,
			).Scan(&userID)

			if err == nil {
				token, err := models.GeneratePasswordResetToken(db, userID)
				if err != nil {
					http.Redirect(w, r, "/forgot-password?error="+url.QueryEscape("Could not generate reset token. Please try again."), http.StatusSeeOther)
					return
				}

				// Development testing only. Remove before deployment.
				log.Printf("Password reset token: %s", token)
			} else if err != sql.ErrNoRows {
				http.Redirect(w, r, "/forgot-password?error="+url.QueryEscape("Something went wrong. Please try again later."), http.StatusSeeOther)
				return
			}

			http.Redirect(w, r, "/forgot-password?sent=1", http.StatusSeeOther)
		}
	}
}
