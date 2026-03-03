package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/internal/models"
	"github.com/patel-mann/notflix/backend/internal/utils"
)

type ContentListItem struct {
	ID              uint           `json:"id"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	Type            string         `json:"type"`
	ReleaseYear     *int           `json:"release_year"`
	DurationMinutes *int           `json:"duration_minutes"`
	Rating          string         `json:"rating"`
	IMDBRating      *float64       `json:"imdb_rating"`
	ThumbnailURL    string         `json:"thumbnail_url"`
	IsFeatured      bool           `json:"is_featured"`
	ViewCount       int            `json:"view_count"`
	Genres          []models.Genre `json:"genres"`
}

// GetAllContent retrieves all content with optional filters
func GetAllContent(w http.ResponseWriter, r *http.Request) {
	limit := r.URL.Query().Get("limit")
	offset := r.URL.Query().Get("offset")
	filter := r.URL.Query().Get("filter")

	var content []models.Content
	query := utils.DB.Preload("Genres")

	l, _ := strconv.Atoi(limit)
	if l > 0 {
		query = query.Limit(l)
	} else {
		query = query.Limit(50)
	}

	o, _ := strconv.Atoi(offset)
	if o > 0 {
		query = query.Offset(o)
	}

	switch filter {
	case "featured":
		query = query.Where("is_featured = ?", true)
	case "movie":
		query = query.Where("type = ?", "movie")
	case "series":
		query = query.Where("type = ?", "series")
	}

	query = query.Order("view_count DESC")

	if err := query.Find(&content).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to get content")
		return
	}

	// Convert to list item to exclude video_url and trailer_url
	list := make([]ContentListItem, len(content))
	for i, c := range content {
		list[i] = ContentListItem{
			ID:              c.ID,
			Title:           c.Title,
			Description:     c.Description,
			Type:            c.Type,
			ReleaseYear:     c.ReleaseYear,
			DurationMinutes: c.DurationMinutes,
			Rating:          c.Rating,
			IMDBRating:      c.IMDBRating,
			ThumbnailURL:    c.ThumbnailURL,
			IsFeatured:      c.IsFeatured,
			ViewCount:       c.ViewCount,
			Genres:          c.Genres,
		}
	}

	RespondWithSuccess(w, http.StatusOK, "", list)
}

// GetContentByID retrieves a single content item
func GetContentByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	content, err := utils.GetContentByID(id)
	if err != nil {
		RespondWithError(w, http.StatusNotFound, "Content not found")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "", content)
}

// CreateContent creates a new movie or series
func CreateContent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title           string   `json:"title"`
		Description     string   `json:"description"`
		Type            string   `json:"type"`
		ReleaseYear     *int     `json:"release_year"`
		DurationMinutes *int     `json:"duration_minutes"`
		Rating          string   `json:"rating"`
		IMDBRating      *float64 `json:"imdb_rating"`
		ThumbnailURL    string   `json:"thumbnail_url"`
		VideoURL        string   `json:"video_url"`
		TrailerURL      string   `json:"trailer_url"`
		IsFeatured      bool     `json:"is_featured"`
		GenreIDs        []uint   `json:"genre_ids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Title == "" || req.Type == "" {
		RespondWithError(w, http.StatusBadRequest, "Title and type are required")
		return
	}

	content := models.Content{
		Title:           req.Title,
		Description:     req.Description,
		Type:            req.Type,
		ReleaseYear:     req.ReleaseYear,
		DurationMinutes: req.DurationMinutes,
		Rating:          req.Rating,
		IMDBRating:      req.IMDBRating,
		ThumbnailURL:    req.ThumbnailURL,
		VideoURL:        req.VideoURL,
		TrailerURL:      req.TrailerURL,
		IsFeatured:      req.IsFeatured,
	}

	if err := utils.DB.Create(&content).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create content")
		return
	}

	if len(req.GenreIDs) > 0 {
		for _, genreID := range req.GenreIDs {
			cg := models.ContentGenre{ContentID: content.ID, GenreID: genreID}
			utils.DB.Create(&cg)
		}
		utils.DB.Preload("Genres").First(&content, content.ID)
	}

	RespondWithSuccess(w, http.StatusCreated, "Content created", content)
}

// UpdateContent updates existing content
func UpdateContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	var req struct {
		Title           string   `json:"title"`
		Description     string   `json:"description"`
		Type            string   `json:"type"`
		ReleaseYear     *int     `json:"release_year"`
		DurationMinutes *int     `json:"duration_minutes"`
		Rating          string   `json:"rating"`
		IMDBRating      *float64 `json:"imdb_rating"`
		ThumbnailURL    string   `json:"thumbnail_url"`
		VideoURL        string   `json:"video_url"`
		TrailerURL      string   `json:"trailer_url"`
		IsFeatured      bool     `json:"is_featured"`
		GenreIDs        []uint   `json:"genre_ids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	updates := map[string]interface{}{
		"title":            req.Title,
		"description":      req.Description,
		"type":             req.Type,
		"release_year":     req.ReleaseYear,
		"duration_minutes": req.DurationMinutes,
		"rating":           req.Rating,
		"imdb_rating":      req.IMDBRating,
		"thumbnail_url":    req.ThumbnailURL,
		"video_url":        req.VideoURL,
		"trailer_url":      req.TrailerURL,
		"is_featured":      req.IsFeatured,
	}

	if err := utils.DB.Model(&models.Content{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to update content")
		return
	}

	if len(req.GenreIDs) > 0 {
		utils.DB.Where("content_id = ?", id).Delete(&models.ContentGenre{})
		for _, genreID := range req.GenreIDs {
			cg := models.ContentGenre{ContentID: uint(id), GenreID: genreID}
			utils.DB.Create(&cg)
		}
	}

	RespondWithSuccess(w, http.StatusOK, "Content updated", nil)
}

// DeleteContent removes content
func DeleteContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	if err := utils.DB.Delete(&models.Content{}, id).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to delete content")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Content deleted", nil)
}

// IncrementViewCount increments the view count for content
func IncrementViewCount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if err := utils.IncrementViewCount(id); err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to update view count")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "View count updated", nil)
}
