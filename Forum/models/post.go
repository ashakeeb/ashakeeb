package models

import (
	"database/sql"
	"time"
)

type Post struct {
	ID           int
	UserID       int
	Username     string
	CategoryID   int
	CategoryName string
	Title        string
	Content      string
	CreatedAt    time.Time
}

func CreatePost(db *sql.DB, userID, categoryID int, title, content string) error {
	query := `
        INSERT INTO posts (user_id, category_id, title, content)
        VALUES (?, ?, ?, ?)
    `

	_, err := db.Exec(query, userID, categoryID, title, content)
	return err
}

func GetAllPosts(db *sql.DB) ([]Post, error) {
	query := `
		SELECT
			posts.id,
			posts.user_id,
			users.username,
			COALESCE(posts.category_id, 0),
			COALESCE(categories.name, 'Uncategorized'),
			posts.title,
			posts.content,
			posts.created_at
		FROM posts
		LEFT JOIN categories
			ON posts.category_id = categories.id
		LEFT JOIN users
			ON posts.user_id = users.id
		ORDER BY posts.created_at DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var post Post

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.CategoryID,
			&post.CategoryName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
func GetPostByID(db *sql.DB, postID int) (Post, error) {
	var post Post

	query := `
        SELECT
            posts.id,
            posts.user_id,
            users.username,
            COALESCE(posts.category_id, 0),
            COALESCE(categories.name, 'Uncategorized'),
            posts.title,
            posts.content,
            posts.created_at
        FROM posts
        LEFT JOIN categories
            ON posts.category_id = categories.id
        LEFT JOIN users
            ON posts.user_id = users.id
        WHERE posts.id = ?
    `

	err := db.QueryRow(query, postID).Scan(
		&post.ID,
		&post.UserID,
		&post.Username,
		&post.CategoryID,
		&post.CategoryName,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
	)

	return post, err
}
func UpdatePost(db *sql.DB, postID, userID int, title, content string, categoryID int) error {
	query := `
        UPDATE posts
        SET title = ?, content = ?, category_id = ?
        WHERE id = ? AND user_id = ?
    `

	_, err := db.Exec(query, title, content, categoryID, postID, userID)

	return err
}
func DeletePost(db *sql.DB, postID, userID int) error {
	query := `
        DELETE FROM posts
        WHERE id = ? AND user_id = ?
    `

	_, err := db.Exec(query, postID, userID)

	return err
}
func GetPostsByCategory(db *sql.DB, categoryID int) ([]Post, error) {
	query := `
		SELECT
			posts.id,
			posts.user_id,
			users.username,
			COALESCE(posts.category_id, 0),
			COALESCE(categories.name, 'Uncategorized'),
			posts.title,
			posts.content,
			posts.created_at
		FROM posts
		LEFT JOIN categories
			ON posts.category_id = categories.id
		LEFT JOIN users
			ON posts.user_id = users.id
		WHERE posts.category_id = ?
		ORDER BY posts.created_at DESC
	`

	rows, err := db.Query(query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var post Post

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.CategoryID,
			&post.CategoryName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
func SearchPosts(db *sql.DB, keyword string) ([]Post, error) {
	query := `
		SELECT
			posts.id,
			posts.user_id,
			users.username,
			COALESCE(posts.category_id, 0),
			COALESCE(categories.name, 'Uncategorized'),
			posts.title,
			posts.content,
			posts.created_at
		FROM posts
		LEFT JOIN categories
			ON posts.category_id = categories.id
		LEFT JOIN users
			ON posts.user_id = users.id
		WHERE posts.title LIKE ? OR posts.content LIKE ?
		ORDER BY posts.created_at DESC
	`

	searchTerm := "%" + keyword + "%"

	rows, err := db.Query(query, searchTerm, searchTerm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var post Post

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.CategoryID,
			&post.CategoryName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
func GetPostsPaginated(db *sql.DB, limit, offset int) ([]Post, error) {
	query := `
		SELECT
			posts.id,
			posts.user_id,
			users.username,
			COALESCE(posts.category_id, 0),
			COALESCE(categories.name, 'Uncategorized'),
			posts.title,
			posts.content,
			posts.created_at
		FROM posts
		LEFT JOIN categories ON posts.category_id = categories.id
		LEFT JOIN users ON posts.user_id = users.id
		ORDER BY posts.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var post Post

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.CategoryID,
			&post.CategoryName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
func GetTotalPosts(db *sql.DB) (int, error) {
	var total int

	query := `SELECT COUNT(*) FROM posts`

	err := db.QueryRow(query).Scan(&total)

	return total, err
}
func GetPostsByCategoryPaginated(db *sql.DB, categoryID, limit, offset int) ([]Post, error) {
	query := `
		SELECT
			posts.id,
			posts.user_id,
			users.username,
			posts.category_id,
			categories.name,
			posts.title,
			posts.content,
			posts.created_at
		FROM posts
		JOIN users ON posts.user_id = users.id
		JOIN categories ON posts.category_id = categories.id
		WHERE posts.category_id = ?
		ORDER BY posts.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := db.Query(query, categoryID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var post Post

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.CategoryID,
			&post.CategoryName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	return posts, rows.Err()
}
func GetTotalPostsByCategory(db *sql.DB, categoryID int) (int, error) {
	var total int

	query := `SELECT COUNT(*) FROM posts WHERE category_id = ?`

	err := db.QueryRow(query, categoryID).Scan(&total)

	return total, err
}
func SearchPostsPaginated(db *sql.DB, keyword string, limit, offset int) ([]Post, error) {
	query := `
		SELECT
			posts.id,
			posts.user_id,
			users.username,
			posts.category_id,
			categories.name,
			posts.title,
			posts.content,
			posts.created_at
		FROM posts
		JOIN users ON posts.user_id = users.id
		JOIN categories ON posts.category_id = categories.id
		WHERE posts.title LIKE ? OR posts.content LIKE ?
		ORDER BY posts.created_at DESC
		LIMIT ? OFFSET ?
	`

	searchTerm := "%" + keyword + "%"

	rows, err := db.Query(query, searchTerm, searchTerm, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var post Post

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.CategoryID,
			&post.CategoryName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	return posts, rows.Err()
}
func GetTotalSearchPosts(db *sql.DB, keyword string) (int, error) {
	var total int

	query := `
		SELECT COUNT(*)
		FROM posts
		WHERE title LIKE ? OR content LIKE ?
	`

	searchTerm := "%" + keyword + "%"

	err := db.QueryRow(query, searchTerm, searchTerm).Scan(&total)

	return total, err
}
func GetPostsByUserID(db *sql.DB, userID int) ([]Post, error) {
	query := `
		SELECT
			posts.id,
			posts.user_id,
			users.username,
			posts.category_id,
			categories.name,
			posts.title,
			posts.content,
			posts.created_at
		FROM posts
		JOIN users ON posts.user_id = users.id
		JOIN categories ON posts.category_id = categories.id
		WHERE posts.user_id = ?
		ORDER BY posts.created_at DESC
	`

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var post Post

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.CategoryID,
			&post.CategoryName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	return posts, rows.Err()
}
