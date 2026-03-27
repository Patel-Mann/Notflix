package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	gorillaHandlers "github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/patel-mann/notflix/backend/auth"
	"github.com/patel-mann/notflix/backend/db"
	"github.com/patel-mann/notflix/backend/election"
	"github.com/patel-mann/notflix/backend/metadata"
	"github.com/patel-mann/notflix/backend/streaming"
)

func main() {
	godotenv.Load()

	db.InitDB()
	defer db.CloseDB()

	electionEnabled := os.Getenv("ELECTION_ENABLED") == "true"
	var electionService *election.ElectionService
	if electionEnabled {
		var err error
		electionService, err = election.NewElectionService()
		if err != nil {
			log.Printf("Warning: Failed to initialize election service: %v (running without replication)", err)
		} else {
			log.Println("Leader election enabled (Lamport timestamps)")

			go electionService.MonitorLeader()

			go func() {
				time.Sleep(2 * time.Second) // wait for other nodes to start and join the cluster
				electionService.StartElection()
			}()
		}
	}

	router := mux.NewRouter()

	router.HandleFunc("/thumbnail/{path:.*}", streaming.ServeThumbnailImage)
	router.HandleFunc("/stream/{id}", streaming.StreamVideo)
	replicateRouter := router.PathPrefix("/internal/replicate").Subrouter()
	replicateRouter.HandleFunc("/user", HandleGenericReplicate[db.User]).Methods("POST")
	replicateRouter.HandleFunc("/content", HandleGenericReplicate[db.Content]).Methods("POST")
	replicateRouter.HandleFunc("/profile", HandleGenericReplicate[db.Profile]).Methods("POST")
	replicateRouter.HandleFunc("/history", HandleGenericReplicate[db.WatchHistory]).Methods("POST")

	if electionService != nil {
		router.HandleFunc("/election/recv", electionService.HandleMessage).Methods("POST")
		router.HandleFunc("/cluster/info", election.GetClusterInfo)
	}

	api := router.PathPrefix("/api").Subrouter()

	if electionService != nil {
		api.Use(createLeaderMiddleware(electionService))
	}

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

	nodeAddr := os.Getenv("NODE_ADDR")
	listenPort := ":8080"
	if nodeAddr != "" {

		parts := strings.Split(nodeAddr, ":")
		if len(parts) > 0 {
			listenPort = ":" + parts[len(parts)-1]
		}
	}

	log.Printf("Server running on http://localhost%s (Node: %s)", listenPort, os.Getenv("NODE_ID"))

	//port := ":8080"
	//log.Printf("Server running on http://localhost%s", port)

	if electionEnabled {
		go func() {
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
			<-sigCh
			log.Println("Shutting down...")
		}()
	}

	log.Fatal(http.ListenAndServe(listenPort, corsHandler(router)))
}

// use GORM's Save method for replication to handle both inserts and updates
func HandleGenericReplicate[T any](w http.ResponseWriter, r *http.Request) {
	var item T
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		log.Printf("[Sync Error] Decode failed: %v", err)
		http.Error(w, "Invalid data", http.StatusBadRequest)
		return
	}

	if err := db.DB.Save(&item).Error; err != nil {
		log.Printf("[Sync Error] DB Save failed: %v", err)
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}

	log.Printf("[Follower] Successfully synced %T to local SQLite", item)
	w.WriteHeader(http.StatusOK)
}

func createLeaderMiddleware(electionService *election.ElectionService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !electionService.IsCurrentLeader() && r.Method != "GET" {
				_, leaderAddr := electionService.GetLeader()
				if leaderAddr != "" {
					log.Printf("Redirecting write request %s %s to leader %s", r.Method, r.URL.Path, leaderAddr)
					http.Redirect(w, r, "http://"+leaderAddr+r.URL.Path, http.StatusTemporaryRedirect)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
