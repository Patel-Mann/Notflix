package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/internal/models"
	"github.com/patel-mann/notflix/backend/internal/utils"
)

// AddToFavorites adds content to favorites
func AddToFavorites(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProfileID uint `json:"profile_id"`
		ContentID uint `json:"content_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var existing models.Favorite
	if err := utils.DB.Where("profile_id = ? AND content_id = ?", req.ProfileID, req.ContentID).First(&existing).Error; err == nil {
		RespondWithError(w, http.StatusConflict, "Already in favorites")
		return
	}

	favorite := models.Favorite{
		ProfileID: req.ProfileID,
		ContentID: req.ContentID,
	}

	if err := utils.DB.Create(&favorite).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to add to favorites")
		return
	}

	RespondWithSuccess(w, http.StatusCreated, "Added to favorites", favorite)
}

// GetFavorites retrieves all favorites for a profile
func GetFavorites(w http.ResponseWriter, r *http.Request) {
	profileID := r.URL.Query().Get("profile_id")
	if profileID == "" {
		RespondWithError(w, http.StatusBadRequest, "profile_id required")
		return
	}

	pid, err := strconv.ParseUint(profileID, 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "invalid profile_id")
		return
	}

	var favorites []models.Favorite
	if err := utils.DB.Where("profile_id = ?", pid).Preload("Content.Genres").Find(&favorites).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to get favorites")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "", favorites)
}

// RemoveFromFavorites removes content from favorites
func RemoveFromFavorites(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid favorite ID")
		return
	}

	if err := utils.DB.Delete(&models.Favorite{}, id).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to remove from favorites")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Removed from favorites", nil)
}
