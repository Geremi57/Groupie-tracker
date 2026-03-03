package handlers

import (
<<<<<<< HEAD
	// "github.com/gin-gonic/gin"
	"fmt"
	"groupie-tracker/api"
	"net/http"
	"encoding/json"
	"groupie-tracker/models"
	"strings"
)

func GetArtists(w http.ResponseWriter, r *http.Request) {
	url := "https://groupietrackers.herokuapp.com/api/artists"

	var artists []models.Artist
	if err := api.FetchJson(url, &artists); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(artists)}


func GetArtistById(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/artists/")

	fmt.Println(r.URL.Path)
	url := "https://groupietrackers.herokuapp.com/api/artists"
	var artists []models.Artist
	api.FetchJson(url, &artists)

	for _, a := range artists {
		if fmt.Sprint(a.ID) == id {

			var rel models.Relation
			api.FetchJson(a.RelationsURL, &rel)

			full := models.FullArtists{
				ID:             a.ID,
				Name:           a.Name,
				Image:          a.Image,
				Members:        a.Members,
				CreationDate:   a.CreationDate,
				FirstAlbum:     a.FirstAlbum,
				DatesLocations: rel.DatesLocations,
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(full)
			return
		}
	}

	http.Error(w, "Artist not found", http.StatusNotFound)
}
=======
	"net/http"
	"strconv"
)

func (e *Env) IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		e.ErrorHandler(w, r, http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		e.ErrorHandler(w, r, http.StatusMethodNotAllowed)
		return
	}

	err := e.Templates.ExecuteTemplate(w, "index.html", e.Artists)
	if err != nil {
		e.ErrorHandler(w, r, http.StatusInternalServerError)
	}
}

func (e *Env) ArtistDetailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")

	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 || id > len(e.Artists) {
		e.ErrorHandler(w, r, http.StatusNotFound)
		return
	}

	artistData := e.Artists[id-1]
	relationData := e.Relations.Index[id-1]

	data := struct {
		Artist interface{}
		Relation interface{}
	}{
		Artist: artistData,
		Relation: relationData,
	}

	err = e.Templates.ExecuteTemplate(w, "artist.html", data)
	if err != nil {
		e.ErrorHandler(w, r, http.StatusInternalServerError)
	}
}
>>>>>>> 1475e03 (artist handler)
