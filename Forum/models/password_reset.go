package models

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"time"
)

func GeneratePasswordResetToken(db *sql.DB, userID int) (string, error) {

	// Generate 32 random bytes.
	randomBytes := make([]byte, 32)

	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", err
	}

	// Convert the random bytes into a token.
	token := hex.EncodeToString(randomBytes)

	// Hash the token before storing it.
	hash := sha256.Sum256([]byte(token))
	hashedToken := hex.EncodeToString(hash[:])

	// Expire the token after 15 minutes.
	expiresAt := time.Now().Add(15 * time.Minute)

	// Invalidate previous unused tokens for this user.
	_, err = db.Exec(
		"UPDATE password_resets SET used = 1 WHERE user_id = ? AND used = 0",
		userID,
	)
	if err != nil {
		return "", err
	}

	// Store the hashed token.
	_, err = db.Exec(
		`INSERT INTO password_resets (user_id, token, expires_at)
		 VALUES (?, ?, ?)`,
		userID,
		hashedToken,
		expiresAt,
	)

	if err != nil {
		return "", err
	}

	// Return the original token.
	return token, nil
}
func VerifyPasswordResetToken(db *sql.DB, token string) (int, error) {

	hash := sha256.Sum256([]byte(token))
	hashedToken := hex.EncodeToString(hash[:])

	var userID int

	err := db.QueryRow(`
		SELECT user_id
		FROM password_resets
		WHERE token = ?
		AND used = 0
		AND expires_at > ?
	`, hashedToken, time.Now()).Scan(&userID)

	if err != nil {
		return 0, err
	}

	return userID, nil
}
func MarkPasswordResetUsed(db *sql.DB, token string) error {

	hash := sha256.Sum256([]byte(token))
	hashedToken := hex.EncodeToString(hash[:])

	_, err := db.Exec(`
		UPDATE password_resets
		SET used = 1
		WHERE token = ?
	`, hashedToken)

	return err
}
