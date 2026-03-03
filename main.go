package main

import (
	// "github.com/gin-gonic/gin"
	"groupie-tracker/handlers"
	"net/http"
)

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")

		// Handle preflight request
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	// r := gin.Default()
	mux := http.NewServeMux()

	Handler := CORSMiddleware(mux)
	
	mux.HandleFunc("/artists", handlers.GetArtists)
	mux.HandleFunc("/artists/", handlers.GetArtistById)

http.ListenAndServe(":8080", Handler)
}
