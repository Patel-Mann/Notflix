package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/internal/models"
	"github.com/patel-mann/notflix/backend/internal/utils"
)

// GetSeasons retrieves all seasons for a content
func GetSeasons(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentID, err := strconv.ParseUint(vars["contentId"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	var seasons []models.Season
	if err := utils.DB.Where("content_id = ?", contentID).Preload("Episodes").Find(&seasons).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to get seasons")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "", seasons)
}

// CreateSeason creates a new season
func CreateSeason(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentID, err := strconv.ParseUint(vars["contentId"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	var req struct {
		SeasonNumber int    `json:"season_number"`
		Title        string `json:"title"`
		ReleaseYear  *int   `json:"release_year"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	season := models.Season{
		ContentID:    uint(contentID),
		SeasonNumber: req.SeasonNumber,
		Title:        req.Title,
		ReleaseYear:  req.ReleaseYear,
	}

	if err := utils.DB.Create(&season).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create season")
		return
	}

	RespondWithSuccess(w, http.StatusCreated, "Season created", season)
}

// UpdateSeason updates a season
func UpdateSeason(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid season ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := utils.DB.Model(&models.Season{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to update season")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Season updated", nil)
}

// DeleteSeason removes a season
func DeleteSeason(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid season ID")
		return
	}

	if err := utils.DB.Delete(&models.Season{}, id).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to delete season")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Season deleted", nil)
}

// GetEpisodes retrieves all episodes for a season
func GetEpisodes(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	seasonID, err := strconv.ParseUint(vars["seasonId"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid season ID")
		return
	}

	var episodes []models.Episode
	if err := utils.DB.Where("season_id = ?", seasonID).Find(&episodes).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to get episodes")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "", episodes)
}

// CreateEpisode creates a new episode
func CreateEpisode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	seasonID, err := strconv.ParseUint(vars["seasonId"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid season ID")
		return
	}

	var episode models.Episode
	if err := json.NewDecoder(r.Body).Decode(&episode); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if episode.Title == "" || episode.EpisodeNumber == 0 {
		RespondWithError(w, http.StatusBadRequest, "Title and episode number are required")
		return
	}

	episode.SeasonID = uint(seasonID)

	if err := utils.DB.Create(&episode).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create episode")
		return
	}

	RespondWithSuccess(w, http.StatusCreated, "Episode created", episode)
}

// UpdateEpisode updates an episode
func UpdateEpisode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid episode ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := utils.DB.Model(&models.Episode{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to update episode")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Episode updated", nil)
}

// DeleteEpisode removes an episode
func DeleteEpisode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid episode ID")
		return
	}

	if err := utils.DB.Delete(&models.Episode{}, id).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to delete episode")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Episode deleted", nil)
}
