package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/patel-mann/notflix/backend/internal/models"
	"github.com/patel-mann/notflix/backend/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

// Register creates a new user account
func Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" || req.FullName == "" {
		RespondWithError(w, http.StatusBadRequest, "Email, password, and full name are required")
		return
	}

	var existingUser models.User
	if err := utils.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		RespondWithError(w, http.StatusConflict, "Email already registered")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	user := models.User{
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FullName:     req.FullName,
		IsAdmin:      false,
		IsActive:     true,
	}

	if err := utils.DB.Create(&user).Error; err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	profile := models.Profile{
		UserID:      user.ID,
		ProfileName: "Main",
		IsKids:      false,
	}
	utils.DB.Create(&profile)

	RespondWithSuccess(w, http.StatusCreated, "User registered successfully", user)
}

// Login authenticates a user
func Login(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, passwordHash, err := utils.GetUserByEmail(credentials.Email)
	if err != nil {
		RespondWithError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(credentials.Password)); err != nil {
		RespondWithError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	utils.DB.Model(&user).Update("last_login", time.Now())

	token := strconv.FormatUint(uint64(user.ID), 10)

	RespondWithSuccess(w, http.StatusOK, "Login successful", map[string]interface{}{
		"user":  user,
		"token": token,
	})
}
