package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"forum/models"
	"html/template"
)

func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			http.ServeFile(w, r, "templates/create-post.html")
			return
		}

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
			http.Error(w, "Please log in first", http.StatusUnauthorized)
			return
		}

		title := r.FormValue("title")
		content := r.FormValue("content")

		if title == "" || content == "" {
			http.Error(w, "Title and content are required", http.StatusBadRequest)
			return
		}

		categoryID, err := strconv.Atoi(r.FormValue("category_id"))
		if err != nil || categoryID <= 0 {
			http.Error(w, "Please select a valid category", http.StatusBadRequest)
			return
		}

		err = models.CreatePost(db, userID, categoryID, title, content)
		if err != nil {
			http.Error(w, "Could not create post", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/posts", http.StatusSeeOther)
	}
}
func AllPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		const postsPerPage = 5

		page, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil || page < 1 {
			page = 1
		}

		offset := (page - 1) * postsPerPage

		categoryID := r.URL.Query().Get("category")
		keyword := r.URL.Query().Get("search")

		var posts []models.Post
		var totalPosts int

		if keyword != "" {
			totalPosts, err = models.GetTotalSearchPosts(db, keyword)
			if err == nil {
				posts, err = models.SearchPostsPaginated(db, keyword, postsPerPage, offset)
			}

		} else if categoryID != "" {
			id, convErr := strconv.Atoi(categoryID)
			if convErr != nil || id <= 0 {
				http.Error(w, "Invalid category", http.StatusBadRequest)
				return
			}

			totalPosts, err = models.GetTotalPostsByCategory(db, id)
			if err == nil {
				posts, err = models.GetPostsByCategoryPaginated(db, id, postsPerPage, offset)
			}

		} else {
			totalPosts, err = models.GetTotalPosts(db)
			if err == nil {
				posts, err = models.GetPostsPaginated(db, postsPerPage, offset)
			}
		}

		if err != nil {
			http.Error(w, "Could not retrieve posts", http.StatusInternalServerError)
			return
		}

		totalPages := (totalPosts + postsPerPage - 1) / postsPerPage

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

		data := struct {
			Posts       []models.Post
			CurrentPage int
			TotalPages  int
			Search      string
			Category    string
			UserID      int
		}{
			Posts:       posts,
			CurrentPage: page,
			TotalPages:  totalPages,
			Search:      keyword,
			Category:    categoryID,
			UserID:      userID,
		}

		tmpl, err := template.New("posts.html").Funcs(template.FuncMap{
			"add": func(a, b int) int {
				return a + b
			},
			"subtract": func(a, b int) int {
				return a - b
			},
		}).ParseFiles("templates/posts.html")

		if err != nil {
			http.Error(w, "Could not load template", http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Could not display posts", http.StatusInternalServerError)
			return
		}
	}
}

func SinglePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")

		postID, err := strconv.Atoi(idStr)
		if err != nil || postID <= 0 {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		post, err := models.GetPostByID(db, postID)
		if err != nil {
			if err == sql.ErrNoRows {
				http.NotFound(w, r)
				return
			}

			http.Error(w, "Could not retrieve post", http.StatusInternalServerError)
			return
		}
		comments, err := models.GetComments(db, postID)
		if err != nil {
			http.Error(w, "Could not retrieve comments", http.StatusInternalServerError)
			return
		}
		likes, dislikes, err := models.GetPostVotes(db, postID)
		if err != nil {
			http.Error(w, "Could not retrieve votes", http.StatusInternalServerError)
			return
		}

		tmpl, err := template.ParseFiles("templates/single-post.html")
		if err != nil {
			http.Error(w, "Could not load template", http.StatusInternalServerError)
			return
		}

		data := struct {
			Post     models.Post
			Comments []models.Comment
			Likes    int
			Dislikes int
			Message  string
		}{
			Post:     post,
			Comments: comments,
			Likes:    likes,
			Dislikes: dislikes,
			Message:  r.URL.Query().Get("message"),
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Could not display post", http.StatusInternalServerError)
			return
		}
		if err != nil {
			http.Error(w, "Could not display post", http.StatusInternalServerError)
			return
		}
	}
}
func EditPostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := Store.Get(r, "forum-session")
		if err != nil {
			http.Error(w, "Session error", http.StatusInternalServerError)
			return
		}

		userID, ok := session.Values["user_id"].(int)
		if !ok {
			http.Error(w, "Please log in first", http.StatusUnauthorized)
			return
		}

		postID, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil || postID <= 0 {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		post, err := models.GetPostByID(db, postID)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		if post.UserID != userID {
			http.Error(w, "You cannot edit this post", http.StatusForbidden)
			return
		}

		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles("templates/edit-post.html")
			if err != nil {
				http.Error(w, "Could not load template", http.StatusInternalServerError)
				return
			}

			tmpl.Execute(w, post)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		title := r.FormValue("title")
		content := r.FormValue("content")

		categoryID, err := strconv.Atoi(r.FormValue("category_id"))
		if err != nil || categoryID <= 0 || title == "" || content == "" {
			http.Error(w, "Please complete all fields", http.StatusBadRequest)
			return
		}

		err = models.UpdatePost(db, postID, userID, title, content, categoryID)
		if err != nil {
			http.Error(w, "Could not update post", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf("/post?id=%d", postID), http.StatusSeeOther)
	}
}
func DeletePostHandler(db *sql.DB) http.HandlerFunc {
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
			http.Error(w, "Please log in first", http.StatusUnauthorized)
			return
		}

		postID, err := strconv.Atoi(r.FormValue("id"))
		if err != nil || postID <= 0 {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		post, err := models.GetPostByID(db, postID)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		if post.UserID != userID {
			http.Error(w, "You cannot delete this post", http.StatusForbidden)
			return
		}

		err = models.DeletePost(db, postID, userID)
		if err != nil {
			http.Error(w, "Could not delete post", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/posts", http.StatusSeeOther)
	}
}
