package main

import (
	"html/template"
	"net/http"
)

type PageData struct {
	Result string
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func home(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, PageData{})
}

func submit(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	text := r.FormValue("text")
	style := r.FormValue("font")

	result := GenerateASCII(text, style)

	data := PageData{
		Result: result,
	}

	tmpl.Execute(w, data)
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/submit", submit)

	println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

