package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"fmt"
)

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

var artists []Artist

var pages *template.Template

func loadArtists() error {// API

    resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
    if err != nil {
        return err
    }
    defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {//website and server cannot crash at any time.
    return fmt.Errorf("API returned status %d", resp.StatusCode)
}

    err = json.NewDecoder(resp.Body).Decode(&artists) // insert artists detail in []Artist struct
    if err != nil {
        return err
    }

    return nil
}


// REST API

func artistsAPI(w http.ResponseWriter, r *http.Request) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)
	

	if err := json.NewEncoder(w).Encode(artists); err != nil {// handle error
    http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
    return
}
}


// Home page

func home(w http.ResponseWriter, r *http.Request) {
	
	if r.URL.Path != "/" { // 404 page not found
		http.NotFound(w, r)
		return

	}
    err := pages.ExecuteTemplate(
        w,
        "index.html",
        artists,
    )

    if err != nil { // 500 error
        http.Error(w, "Template error", http.StatusInternalServerError)
        return
    }
}


// Artist details page

func artistPage(w http.ResponseWriter, r *http.Request) {

	idString := strings.TrimPrefix(
		r.URL.Path,
		"/artist/",
	)

	id, err := strconv.Atoi(idString)

	if err != nil {
		http.Error(w,"Invalid ID",400)
		return
	}


	for _, artist := range artists {

		if artist.ID == id {

			pages.ExecuteTemplate(
				w,
				"artist.html",
				artist,
			)

			return
		}
	}


	http.Error(
		w,
		"Artist not found",
		404,
	)
}



func main(){

	var err error

	pages, err = template.ParseFiles(
    "templates/index.html",
    "templates/artist.html",
)

if err != nil {
    println("Template error:", err.Error())
    return
}

	
	if err := loadArtists(); err != nil {
    println(err.Error())
    return
}


	http.HandleFunc(
		"/api/artists",
		artistsAPI,
	)


	http.HandleFunc(
		"/artist/",
		artistPage,
	)


	http.HandleFunc(
		"/",
		home,
	)


	println(
		"Server running: http://localhost:8080",
	)


	if err := http.ListenAndServe(":8080", nil); err != nil {
    println(err.Error())
	}
}