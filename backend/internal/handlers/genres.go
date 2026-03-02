package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/internal/models"
	"github.com/patel-mann/notflix/backend/internal/utils"
)

// GetAllGenres retrieves all genres
func GetAllGenres(w http.ResponseWriter, r *http.Request) {
	var genres []models.Genre
	if err := utils.DB.Find(&genres).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to get genres")
		return
	}
	RespondWithSuccess(w, http.StatusOK, "", genres)
}

// CreateGenre creates a new genre
func CreateGenre(w http.ResponseWriter, r *http.Request) {
	var genre models.Genre
	if err := json.NewDecoder(r.Body).Decode(&genre); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if genre.Name == "" || genre.Slug == "" {
		RespondWithError(w, http.StatusBadRequest, "Name and slug are required")
		return
	}

	if err := utils.DB.Create(&genre).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create genre")
		return
	}

	RespondWithSuccess(w, http.StatusCreated, "Genre created", genre)
}

// UpdateGenre updates a genre
func UpdateGenre(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid genre ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := utils.DB.Model(&models.Genre{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to update genre")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Genre updated", nil)
}

// DeleteGenre removes a genre
func DeleteGenre(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid genre ID")
		return
	}

	if err := utils.DB.Delete(&models.Genre{}, id).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to delete genre")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Genre deleted", nil)
}
