package models

import (
	"database/sql"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int
	Username string
	Email    string
	Password string
}

func RegisterUser(db *sql.DB, username, email, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	query := `
        INSERT INTO users (username, email, password)
        VALUES (?, ?, ?)
    `

	_, err = db.Exec(query, username, email, string(hashedPassword))
	return err
}

func AuthenticateUser(db *sql.DB, username, password string) error {
	var hashedPassword string

	query := `SELECT password FROM users WHERE username = ?`

	err := db.QueryRow(query, username).Scan(&hashedPassword)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	)

	return err
}

func LoginUser(db *sql.DB, username, password string) error {
	var hashedPassword string

	query := `SELECT password FROM users WHERE username = ?`

	err := db.QueryRow(query, username).Scan(&hashedPassword)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	)

	return err
}
func GetUserID(db *sql.DB, username string) (int, error) {
	var userID int

	query := `SELECT id FROM users WHERE username = ?`

	err := db.QueryRow(query, username).Scan(&userID)

	return userID, err
}
func GetUserByID(db *sql.DB, userID int) (User, error) {
	var user User

	query := `
		SELECT id, username, email
		FROM users
		WHERE id = ?
	`

	err := db.QueryRow(query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
	)

	return user, err
}
func UpdateUserProfile(db *sql.DB, userID int, username, email string) error {
	query := `
		UPDATE users
		SET username = ?, email = ?
		WHERE id = ?
	`

	_, err := db.Exec(query, username, email, userID)

	return err
}
func IsProfileTaken(db *sql.DB, userID int, username, email string) (bool, error) {
	var count int

	query := `
		SELECT COUNT(*)
		FROM users
		WHERE (username = ? OR email = ?)
		AND id != ?
	`

	err := db.QueryRow(query, username, email, userID).Scan(&count)

	return count > 0, err
}
func ChangePassword(db *sql.DB, userID int, currentPassword, newPassword string) error {
	var hashedPassword string

	err := db.QueryRow(
		"SELECT password FROM users WHERE id = ?",
		userID,
	).Scan(&hashedPassword)

	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(currentPassword),
	)

	if err != nil {
		return err
	}

	newHashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(newPassword),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	_, err = db.Exec(
		"UPDATE users SET password = ? WHERE id = ?",
		string(newHashedPassword),
		userID,
	)

	return err
}
