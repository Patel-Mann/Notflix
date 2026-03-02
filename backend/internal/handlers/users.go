package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/internal/models"
	"github.com/patel-mann/notflix/backend/internal/utils"
)

// GetProfile retrieves a user by ID
func GetProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var user models.User
	if err := utils.DB.Preload("Profiles").First(&user, id).Error; err != nil {
		RespondWithError(w, http.StatusNotFound, "User not found")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "", user)
}

// UpdateProfile updates user information
func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := utils.DB.Model(&models.User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to update profile")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Profile updated", nil)
}

// CreateProfile creates a new profile for a user
func CreateProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["userId"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req struct {
		ProfileName string `json:"profile_name"`
		AvatarURL   string `json:"avatar_url"`
		IsKids      bool   `json:"is_kids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	profile := models.Profile{
		UserID:      uint(userID),
		ProfileName: req.ProfileName,
		AvatarURL:   req.AvatarURL,
		IsKids:      req.IsKids,
	}

	if err := utils.DB.Create(&profile).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create profile")
		return
	}

	RespondWithSuccess(w, http.StatusCreated, "Profile created", profile)
}

// GetProfiles retrieves all profiles for a user
func GetProfiles(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["userId"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var profiles []models.Profile
	if err := utils.DB.Where("user_id = ?", userID).Find(&profiles).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to get profiles")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "", profiles)
}

// UpdateProfileHandler updates a profile
func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid profile ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := utils.DB.Model(&models.Profile{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to update profile")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Profile updated", nil)
}

// DeleteProfile deletes a profile
func DeleteProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid profile ID")
		return
	}

	if err := utils.DB.Delete(&models.Profile{}, id).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to delete profile")
		return
	}

	RespondWithSuccess(w, http.StatusOK, "Profile deleted", nil)
}
