package handlers

import (
	"net/http"
	"os"
	"time"

	"github.com/gorilla/sessions"
)

var Store = sessions.NewCookieStore(
	[]byte(os.Getenv("SESSION_SECRET")),
)

func init() {
	secret := os.Getenv("SESSION_SECRET")

	if len(secret) < 32 {
		panic("SESSION_SECRET must be at least 32 characters long")
	}

	Store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   int((24 * time.Hour).Seconds()),
		HttpOnly: true,
		Secure:   os.Getenv("COOKIE_SECURE") == "true",
		SameSite: http.SameSiteLaxMode,
	}
}
