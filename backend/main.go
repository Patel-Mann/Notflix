package main

import (
	"log"
	"net/http"

	gorillaHandlers "github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/auth"
	"github.com/patel-mann/notflix/backend/db"
	"github.com/patel-mann/notflix/backend/metadata"
	"github.com/patel-mann/notflix/backend/streaming"
)

func main() {
	db.InitDB()
	defer db.CloseDB()

	router := mux.NewRouter()

	router.HandleFunc("/thumbnail/{path:.*}", streaming.ServeThumbnailImage)
	router.HandleFunc("/stream/{id}", streaming.StreamVideo)

	api := router.PathPrefix("/api").Subrouter()

	api.HandleFunc("/auth/register", auth.Register).Methods("POST")
	api.HandleFunc("/auth/login", auth.Login).Methods("POST")

	api.HandleFunc("/users/{id}", metadata.GetUser).Methods("GET")
	api.HandleFunc("/users/{id}", metadata.UpdateUser).Methods("PUT")
	api.HandleFunc("/users/{userId}/profiles", metadata.CreateProfile).Methods("POST")
	api.HandleFunc("/users/{userId}/profiles", metadata.GetProfiles).Methods("GET")
	api.HandleFunc("/profiles/{id}", metadata.UpdateProfile).Methods("PUT")
	api.HandleFunc("/profiles/{id}", metadata.DeleteProfile).Methods("DELETE")

	api.HandleFunc("/media", metadata.GetAllContent).Methods("GET")
	api.HandleFunc("/media/{id}", metadata.GetContentByID).Methods("GET")
	api.HandleFunc("/content", metadata.GetAllContent).Methods("GET")
	api.HandleFunc("/content", metadata.CreateContent).Methods("POST")
	api.HandleFunc("/content/{id}", metadata.GetContentByID).Methods("GET")
	api.HandleFunc("/content/{id}", metadata.UpdateContent).Methods("PUT")
	api.HandleFunc("/content/{id}", metadata.DeleteContent).Methods("DELETE")
	api.HandleFunc("/content/{id}/view", metadata.IncrementViewCount).Methods("POST")

	api.HandleFunc("/genres", metadata.GetAllGenres).Methods("GET")
	api.HandleFunc("/genres", metadata.CreateGenre).Methods("POST")
	api.HandleFunc("/genres/{id}", metadata.UpdateGenre).Methods("PUT")
	api.HandleFunc("/genres/{id}", metadata.DeleteGenre).Methods("DELETE")

	api.HandleFunc("/content/{contentId}/seasons", metadata.GetSeasons).Methods("GET")
	api.HandleFunc("/content/{contentId}/seasons", metadata.CreateSeason).Methods("POST")
	api.HandleFunc("/seasons/{id}", metadata.UpdateSeason).Methods("PUT")
	api.HandleFunc("/seasons/{id}", metadata.DeleteSeason).Methods("DELETE")

	api.HandleFunc("/seasons/{seasonId}/episodes", metadata.GetEpisodes).Methods("GET")
	api.HandleFunc("/seasons/{seasonId}/episodes", metadata.CreateEpisode).Methods("POST")
	api.HandleFunc("/episodes/{id}", metadata.UpdateEpisode).Methods("PUT")
	api.HandleFunc("/episodes/{id}", metadata.DeleteEpisode).Methods("DELETE")

	api.HandleFunc("/favorites", metadata.AddToFavorites).Methods("POST")
	api.HandleFunc("/favorites", metadata.GetFavorites).Methods("GET")
	api.HandleFunc("/favorites/{id}", metadata.RemoveFromFavorites).Methods("DELETE")

	api.HandleFunc("/watch-history", metadata.AddToWatchHistory).Methods("POST")
	api.HandleFunc("/watch-history", metadata.GetWatchHistory).Methods("GET")
	api.HandleFunc("/watch-history", metadata.ClearWatchHistory).Methods("DELETE")

	api.HandleFunc("/search", metadata.Search).Methods("GET")
	api.HandleFunc("/stats", metadata.GetStats).Methods("GET")

	corsHandler := gorillaHandlers.CORS(
		gorillaHandlers.AllowedOrigins([]string{"*"}),
		gorillaHandlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		gorillaHandlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
	)

	port := ":8080"
	log.Printf("Server running on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, corsHandler(router)))
}
