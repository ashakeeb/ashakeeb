package main

import (
	"fmt"
	"net/http"
)

func main() {

	http.HandleFunc("/", home)

	http.HandleFunc("/ascii-art", asciiArtHandler)

	fmt.Println("Server running at http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
	}
}
