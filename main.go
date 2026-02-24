package main

import (
	"log"
	"net/http"
	"strings"

	"github.com/patel-mann/notflix/internal/handlers"
	"github.com/patel-mann/notflix/internal/utils"
)

func main() {
	utils.InitDB()
	defer utils.CloseDB()

	http.HandleFunc("/", handlers.ServeHTML)
	http.HandleFunc("/thumbnail/", handlers.ServeThumbnail)
	http.HandleFunc("/api/content", handlers.GetContent)
	http.HandleFunc("/api/content/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/view") {
			handlers.UpdateViewCount(w, r)
		} else {
			handlers.GetContentByID(w, r)
		}
	})
	http.HandleFunc("/api/search", handlers.SearchContent)
	http.HandleFunc("/api/login", handlers.Login)
	http.HandleFunc("/stream/", handlers.StreamVideo)

	port := ":8080"
	log.Printf("Server running on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
