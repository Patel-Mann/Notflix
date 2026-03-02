package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/patel-mann/notflix/backend/internal/models"
	"github.com/patel-mann/notflix/backend/internal/utils"
)

// AddToWatchHistory adds or updates watch history
func AddToWatchHistory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProfileID       uint  `json:"profile_id"`
		ContentID       uint  `json:"content_id"`
		EpisodeID       *uint `json:"episode_id"`
		ProgressSeconds int   `json:"progress_seconds"`
		Completed       bool  `json:"completed"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var history models.WatchHistory
	err := utils.DB.Where("profile_id = ? AND content_id = ?", req.ProfileID, req.ContentID).First(&history).Error

	if err == nil {
		updates := map[string]interface{}{
			"progress_seconds": req.ProgressSeconds,
			"completed":        req.Completed,
			"last_watched":     time.Now(),
		}
		if req.EpisodeID != nil {
			updates["episode_id"] = *req.EpisodeID
		}
		utils.DB.Model(&history).Updates(updates)
		RespondWithSuccess(w, http.StatusOK, "Watch history updated", history)
		return
	}

	history = models.WatchHistory{
		ProfileID:       req.ProfileID,
		ContentID:       req.ContentID,
		EpisodeID:       req.EpisodeID,
		ProgressSeconds: req.ProgressSeconds,
		Completed:       req.Completed,
		LastWatched:     time.Now(),
	}

	if err := utils.DB.Create(&history).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to add to watch history")
		return
	}

	RespondWithSuccess(w, http.StatusCreated, "Added to watch history", history)
}

// GetWatchHistory retrieves watch history for a profile
func GetWatchHistory(w http.ResponseWriter, r *http.Request) {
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

	var history []models.WatchHistory
	if err := utils.DB.Where("profile_id = ?", pid).Preload("Content").Order("last_watched DESC").Limit(20).Find(&history).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to get watch history")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "", history)
}

// ClearWatchHistory clears watch history for a profile
func ClearWatchHistory(w http.ResponseWriter, r *http.Request) {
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

	if err := utils.DB.Where("profile_id = ?", pid).Delete(&models.WatchHistory{}).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to clear watch history")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Watch history cleared", nil)
}
