package main

import (
	"log"
	"net/http"

	gorillaHandlers "github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/internal/utils"

	httpHandler "github.com/patel-mann/notflix/backend/internal/handlers"
)

func main() {
	utils.InitDB()
	defer utils.CloseDB()

	router := mux.NewRouter()

	// Static file serving
	router.HandleFunc("/thumbnail/{path:.*}", httpHandler.ServeThumbnail)
	router.HandleFunc("/stream/{id}", httpHandler.StreamVideo)

	// API Routes
	api := router.PathPrefix("/api").Subrouter()

	// Auth
	api.HandleFunc("/auth/register", httpHandler.Register).Methods("POST")
	api.HandleFunc("/auth/login", httpHandler.Login).Methods("POST")
	api.HandleFunc("/users/{id}", httpHandler.GetProfile).Methods("GET")
	api.HandleFunc("/users/{id}", httpHandler.UpdateProfile).Methods("PUT")

	// Profiles
	api.HandleFunc("/users/{userId}/profiles", httpHandler.CreateProfile).Methods("POST")
	api.HandleFunc("/users/{userId}/profiles", httpHandler.GetProfiles).Methods("GET")
	api.HandleFunc("/profiles/{id}", httpHandler.UpdateProfileHandler).Methods("PUT")
	api.HandleFunc("/profiles/{id}", httpHandler.DeleteProfile).Methods("DELETE")

	// Content
	api.HandleFunc("/content", httpHandler.GetAllContent).Methods("GET")
	api.HandleFunc("/content", httpHandler.CreateContent).Methods("POST")
	api.HandleFunc("/content/{id}", httpHandler.GetContentByID).Methods("GET")
	api.HandleFunc("/content/{id}", httpHandler.UpdateContent).Methods("PUT")
	api.HandleFunc("/content/{id}", httpHandler.DeleteContent).Methods("DELETE")
	api.HandleFunc("/content/{id}/view", httpHandler.IncrementViewCount).Methods("POST")

	// Genres
	api.HandleFunc("/genres", httpHandler.GetAllGenres).Methods("GET")
	api.HandleFunc("/genres", httpHandler.CreateGenre).Methods("POST")
	api.HandleFunc("/genres/{id}", httpHandler.UpdateGenre).Methods("PUT")
	api.HandleFunc("/genres/{id}", httpHandler.DeleteGenre).Methods("DELETE")

	// Seasons
	api.HandleFunc("/content/{contentId}/seasons", httpHandler.GetSeasons).Methods("GET")
	api.HandleFunc("/content/{contentId}/seasons", httpHandler.CreateSeason).Methods("POST")
	api.HandleFunc("/seasons/{id}", httpHandler.UpdateSeason).Methods("PUT")
	api.HandleFunc("/seasons/{id}", httpHandler.DeleteSeason).Methods("DELETE")

	// Episodes
	api.HandleFunc("/seasons/{seasonId}/episodes", httpHandler.GetEpisodes).Methods("GET")
	api.HandleFunc("/seasons/{seasonId}/episodes", httpHandler.CreateEpisode).Methods("POST")
	api.HandleFunc("/episodes/{id}", httpHandler.UpdateEpisode).Methods("PUT")
	api.HandleFunc("/episodes/{id}", httpHandler.DeleteEpisode).Methods("DELETE")

	// Favorites
	api.HandleFunc("/favorites", httpHandler.AddToFavorites).Methods("POST")
	api.HandleFunc("/favorites", httpHandler.GetFavorites).Methods("GET")
	api.HandleFunc("/favorites/{id}", httpHandler.RemoveFromFavorites).Methods("DELETE")

	// Watch History
	api.HandleFunc("/watch-history", httpHandler.AddToWatchHistory).Methods("POST")
	api.HandleFunc("/watch-history", httpHandler.GetWatchHistory).Methods("GET")
	api.HandleFunc("/watch-history", httpHandler.ClearWatchHistory).Methods("DELETE")

	// Search
	api.HandleFunc("/search", httpHandler.SearchContent).Methods("GET")

	// Stats
	api.HandleFunc("/stats", httpHandler.GetStats).Methods("GET")

	// CORS
	corsHandler := gorillaHandlers.CORS(
		gorillaHandlers.AllowedOrigins([]string{"*"}),
		gorillaHandlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		gorillaHandlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
	)

	port := ":8080"
	log.Printf("Server running on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, corsHandler(router)))
}
