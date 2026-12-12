package handlers

import (
	"database/sql"
	"forum/models"
	"html/template"
	"net/http"
	"net/url"
)

func RegisterHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := Store.Get(r, "forum-session")
		if err != nil {
			http.Error(w, "Session error", http.StatusInternalServerError)
			return
		}

		if session.Values["user_id"] != nil {
			http.Redirect(w, r, "/posts", http.StatusSeeOther)
			return
		}

		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/register.html")
			if err != nil {
				http.Error(w, "Could not load template", http.StatusInternalServerError)
				return
			}

			data := struct {
				Message string
			}{
				Message: r.URL.Query().Get("message"),
			}

			tmpl.Execute(w, data)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		if username == "" || email == "" || password == "" {
			http.Redirect(w, r, "/register?message="+url.QueryEscape("All fields are required"), http.StatusSeeOther)
			return
		}

		if password != confirmPassword {
			http.Redirect(w, r, "/register?message="+url.QueryEscape("Passwords do not match"), http.StatusSeeOther)
			return
		}

		err = models.RegisterUser(db, username, email, password)
		if err != nil {
			http.Redirect(w, r, "/register?message="+url.QueryEscape("Username or email is already registered. Please try different details."), http.StatusSeeOther)
			return
		}

		http.Redirect(w, r, "/login?success="+url.QueryEscape("Registration successful! You can now log in."), http.StatusSeeOther)
	}
}

func LoginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := Store.Get(r, "forum-session")
		if err != nil {
			http.Error(w, "Session error", http.StatusInternalServerError)
			return
		}

		if session.Values["user_id"] != nil {
			http.Redirect(w, r, "/posts", http.StatusSeeOther)
			return
		}

		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/login.html")
			if err != nil {
				http.Error(w, "Could not load template", http.StatusInternalServerError)
				return
			}

			data := struct {
				Message string
				Success string
			}{
				Message: r.URL.Query().Get("message"),
				Success: r.URL.Query().Get("success"),
			}

			tmpl.Execute(w, data)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		username := r.FormValue("username")
		password := r.FormValue("password")

		err = models.LoginUser(db, username, password)
		if err != nil {
			http.Redirect(w, r, "/login?message="+url.QueryEscape("Invalid username or password"), http.StatusSeeOther)
			return
		}

		session, err = Store.Get(r, "forum-session")
		if err != nil {
			http.Error(w, "Session error", http.StatusInternalServerError)
			return
		}

		userID, err := models.GetUserID(db, username)
		if err != nil {
			http.Error(w, "Could not find user", http.StatusInternalServerError)
			return
		}

		session.Values["username"] = username
		session.Values["user_id"] = userID

		err = session.Save(r, w)
		if err != nil {
			http.Error(w, "Could not save session", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/posts", http.StatusSeeOther)
	}
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	session, err := Store.Get(r, "forum-session")
	if err != nil {
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	session.Values = make(map[interface{}]interface{})
	session.Options.MaxAge = -1

	err = session.Save(r, w)
	if err != nil {
		http.Error(w, "Could not logout", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
