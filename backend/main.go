package main

import (
	"context"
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
	"github.com/patel-mann/notflix/backend/replication"
	"github.com/patel-mann/notflix/backend/rpc"
	"github.com/patel-mann/notflix/backend/streaming"
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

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
			log.Println("Leader election enabled (Bully Algorithm)")

			replicationService, err := replication.NewReplicationService(electionService)
			if err != nil {
				log.Printf("Warning: Failed to initialize replication service: %v", err)
			} else {
				election.PreLeadershipHook = func() {
					replicationService.SyncReplicationBeforeLeadership()
				}
				go replicationService.StartReplicationHeartbeat()
				go replicationService.StartCatchupWorker()

				rpc.RegisterReplicationService(replicationService)
			}

			rpc.RegisterElectionService(electionService)

			go electionService.MonitorLeader()

			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				electionService.DiscoverCluster(ctx)
			}()
		}
	}

	if err := rpc.StartRPCServer(); err != nil {
		log.Printf("Warning: Failed to start RPC server: %v", err)
	}

	router := mux.NewRouter()

	router.HandleFunc("/thumbnail/{path:.*}", streaming.ServeThumbnailImage)
	router.HandleFunc("/stream/{id}", streaming.StreamVideo)

	if electionService != nil {
		router.HandleFunc("/election/recv", electionService.HandleMessage).Methods("POST")
		router.HandleFunc("/cluster/info", election.GetClusterInfo)
	}

	replicationService := replication.GetReplicationService()
	if replicationService != nil {
		router.HandleFunc("/replication/recv", replicationService.HandleReplication).Methods("POST")
		router.HandleFunc("/replication/catchup", replication.HandleCatchup).Methods("GET")
		router.HandleFunc("/replication/status", replication.GetReplicationStatus)
	}

	api := router.PathPrefix("/api").Subrouter()

	if electionService != nil {
		api.Use(createLeaderMiddleware(electionService))
	}

	api.HandleFunc("/auth/register", auth.Register).Methods("POST")
	api.HandleFunc("/auth/login", auth.Login).Methods("POST")

	api.HandleFunc("/users/{id}", metadata.GetUser).Methods("GET")
	api.HandleFunc("/users/{id}", metadata.UpdateUser).Methods("PUT")
	// api.HandleFunc("/users/{userId}/profiles", metadata.CreateProfile).Methods("POST")
	// api.HandleFunc("/users/{userId}/profiles", metadata.GetProfiles).Methods("GET")
	// api.HandleFunc("/profiles/{id}", metadata.UpdateProfile).Methods("PUT")
	// api.HandleFunc("/profiles/{id}", metadata.DeleteProfile).Methods("DELETE")

	// api.HandleFunc("/media", metadata.GetAllContent).Methods("GET")
	api.HandleFunc("/media/{id}", metadata.GetContentByID).Methods("GET")
	api.HandleFunc("/content", metadata.GetAllContent).Methods("GET")
	api.HandleFunc("/content", metadata.CreateContent).Methods("POST")
	api.HandleFunc("/content/{id}", metadata.GetContentByID).Methods("GET")
	api.HandleFunc("/content/{id}", metadata.UpdateContent).Methods("PUT")
	api.HandleFunc("/content/{id}", metadata.DeleteContent).Methods("DELETE")

	api.HandleFunc("/genres", metadata.GetAllGenres).Methods("GET")
	api.HandleFunc("/genres", metadata.CreateGenre).Methods("POST")
	// api.HandleFunc("/genres/{id}", metadata.UpdateGenre).Methods("PUT")
	// api.HandleFunc("/genres/{id}", metadata.DeleteGenre).Methods("DELETE")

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

	port := getEnv("PORT", ":8080")
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}
	log.Printf("Server running on http://localhost%s", port)

	if electionEnabled {
		go func() {
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
			<-sigCh
			log.Println("Shutting down...")
		}()
	}

	log.Fatal(http.ListenAndServe(port, corsHandler(router)))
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
