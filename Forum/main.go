package main

import (
	"fmt"
	"forum/database"
	"forum/handlers"
	"forum/middleware"
	"html/template"
	"log"
	"net/http"

	"github.com/gorilla/sessions"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("templates/login.html")
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}

		username := r.FormValue("username")
		password := r.FormValue("password")

		fmt.Fprintf(w, "Username: %s\n", username)
		fmt.Fprintf(w, "Password received successfully: %t", password != "")
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("templates/register.html")
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}

		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		if password != confirmPassword {
			http.Error(w, "Passwords do not match", http.StatusBadRequest)
			return
		}

		fmt.Fprintf(w, "Registration data received for: %s (%s)", username, email)
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

func postsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "All Posts")
}

var store = sessions.NewCookieStore(
	[]byte("forum-secret-key-change-this-later"),
)

func main() {

	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = database.CreateTables(db)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected successfully")
	log.Println("Database tables created successfully")

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/login", handlers.LoginHandler(db))
	http.HandleFunc("/forgot-password", handlers.ForgotPasswordHandler(db))
	http.HandleFunc("/reset-password", handlers.ResetPasswordHandler(db))
	http.HandleFunc("/register", handlers.RegisterHandler(db))
	http.HandleFunc("/profile", middleware.RequireLogin(handlers.ProfileHandler(db)))
	http.HandleFunc("/profile/edit", middleware.RequireLogin(handlers.EditProfileHandler(db)))
	http.HandleFunc("/profile/change-password", middleware.RequireLogin(handlers.ChangePasswordHandler(db)))
	http.HandleFunc("/posts", middleware.RequireLogin(handlers.AllPostsHandler(db)))
	http.HandleFunc("/post", middleware.RequireLogin(handlers.SinglePostHandler(db)))
	http.HandleFunc("/posts/create", middleware.RequireLogin(handlers.CreatePostHandler(db)))
	http.HandleFunc("/posts/edit", middleware.RequireLogin(handlers.EditPostHandler(db)))
	http.HandleFunc("/posts/delete", middleware.RequireLogin(handlers.DeletePostHandler(db)))
	http.HandleFunc("/comments/create", middleware.RequireLogin(handlers.CreateCommentHandler(db)))
	http.HandleFunc("/comments/edit", middleware.RequireLogin(handlers.EditCommentHandler(db)))
	http.HandleFunc("/comments/delete", middleware.RequireLogin(handlers.DeleteCommentHandler(db)))
	http.HandleFunc("/comments/vote", middleware.RequireLogin(handlers.CommentVoteHandler(db)))
	http.HandleFunc("/votes", middleware.RequireLogin(handlers.VoteHandler(db)))
	http.HandleFunc("/logout", handlers.LogoutHandler)

	fmt.Println("Server running at http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
