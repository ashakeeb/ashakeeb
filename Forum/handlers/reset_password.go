package handlers

import (
	"database/sql"
	"forum/models"
	"html/template"
	"net/http"
	"net/url"

	"golang.org/x/crypto/bcrypt"
)

func ResetPasswordHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/reset-password.html")
			if err != nil {
				http.Error(w, "Could not load template", http.StatusInternalServerError)
				return
			}

			data := struct {
				Token   string
				Message string
			}{
				Token:   r.URL.Query().Get("token"),
				Message: r.URL.Query().Get("message"),
			}

			tmpl.Execute(w, data)
			return
		}

		if r.Method == http.MethodPost {
			token := r.FormValue("token")
			newPassword := r.FormValue("new_password")
			confirmPassword := r.FormValue("confirm_password")

			if newPassword != confirmPassword {
				http.Redirect(w, r, "/reset-password?token="+url.QueryEscape(token)+"&message="+url.QueryEscape("Passwords do not match"), http.StatusSeeOther)
				return
			}

			if len(newPassword) < 8 {
				http.Redirect(w, r, "/reset-password?token="+url.QueryEscape(token)+"&message="+url.QueryEscape("Password must be at least 8 characters"), http.StatusSeeOther)
				return
			}

			userID, err := models.VerifyPasswordResetToken(db, token)
			if err != nil {
				http.Redirect(w, r, "/reset-password?message="+url.QueryEscape("Invalid or expired reset link. Please request a new one."), http.StatusSeeOther)
				return
			}

			hashedPassword, err := bcrypt.GenerateFromPassword(
				[]byte(newPassword),
				bcrypt.DefaultCost,
			)
			if err != nil {
				http.Redirect(w, r, "/reset-password?token="+url.QueryEscape(token)+"&message="+url.QueryEscape("Could not secure password. Please try again."), http.StatusSeeOther)
				return
			}

			_, err = db.Exec(
				"UPDATE users SET password = ? WHERE id = ?",
				string(hashedPassword),
				userID,
			)
			if err != nil {
				http.Redirect(w, r, "/reset-password?token="+url.QueryEscape(token)+"&message="+url.QueryEscape("Could not update password. Please try again."), http.StatusSeeOther)
				return
			}

			err = models.MarkPasswordResetUsed(db, token)
			if err != nil {
				http.Redirect(w, r, "/reset-password?token="+url.QueryEscape(token)+"&message="+url.QueryEscape("Could not complete password reset. Please try again."), http.StatusSeeOther)
				return
			}

			http.Redirect(w, r, "/login?message="+url.QueryEscape("Password reset successfully! You can now log in."), http.StatusSeeOther)
		}
	}
}
