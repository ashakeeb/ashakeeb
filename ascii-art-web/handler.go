package main

import (
	//"fmt"
	"html/template"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) { // index.html page
	if r.URL.Path != "/" { // 404 page not found
		http.NotFound(w, r)
		return

	}

	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	data := struct {
		Result string
	}{
		Result: "",
	}

	tmpl.Execute(w, data)
}

func asciiArtHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()

	text := r.FormValue("text")
	style := r.FormValue("banner")

	result, err := GenerateASCII(text, style) // calling it in asciiArt.go

	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError) // when is missing like shadow.txt
		return
	}

	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	data := struct {
		Result string
	}{
		Result: result,
	}

	tmpl.Execute(w, data)

}
