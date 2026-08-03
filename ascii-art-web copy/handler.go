package main

import (
	"fmt"
	"net/http"
)

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	result := GenerateASCII(text, banner)

	fmt.Fprint(w, result)
}