package handlers

import "github.com/gorilla/sessions"

var Store = sessions.NewCookieStore(
	[]byte("forum-secret-key-change-this-later"),
)
