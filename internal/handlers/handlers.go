package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"github.com/patel-mann/notflix/internal/models"
	"github.com/patel-mann/notflix/internal/utils"
)

func ServeHTML(w http.ResponseWriter, r *http.Request) {
	content, err := utils.GetAllContent(100)
	if err != nil {
		log.Println("Database error:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := models.PageData{
		Title:   "Movie Browser",
		Content: content,
	}

	utils.Render(w, "home.html", data)
}

func StreamVideo(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.NotFound(w, r)
		return
	}

	contentID := parts[2]

	videoURL, err := utils.GetVideoURL(contentID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	utils.ServeVideo(w, r, videoURL)
}

func ServeThumbnail(w http.ResponseWriter, r *http.Request) {
	// Extract thumbnail path from URL: /thumbnail/movie_name/image.jpg
	thumbnailPath := strings.TrimPrefix(r.URL.Path, "/thumbnail/")
	utils.ServeThumbnail(w, thumbnailPath)
}

func GetContent(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("filter")

	content, err := utils.GetContentByFilter(filter)
	if err != nil {
		log.Println("Database error:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Returning %d content items", len(content))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(content)
}

func GetContentByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.NotFound(w, r)
		return
	}

	id := parts[3]

	content, err := utils.GetContentByID(id)
	if err != nil {
		log.Println("Content not found:", err)
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(content)
}

func UpdateViewCount(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.NotFound(w, r)
		return
	}

	id := parts[3]

	err := utils.IncrementViewCount(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func SearchContent(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	content, err := utils.SearchContent(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(content)
}

func Login(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, passwordHash, err := utils.GetUserByEmail(credentials.Email)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(credentials.Password)); err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	utils.UpdateLastLogin(user.ID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
