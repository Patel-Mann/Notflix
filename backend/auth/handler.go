package auth

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/patel-mann/notflix/backend/common"
	"github.com/patel-mann/notflix/backend/db"
	"github.com/patel-mann/notflix/backend/election"
)

func Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" || req.FullName == "" {
		common.RespondWithError(w, http.StatusBadRequest, "Email, password, and full name are required")
		return
	}

	var existingUser db.User
	if err := db.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		common.RespondWithError(w, http.StatusConflict, "Email already registered")
		return
	}

	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	user := db.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		IsAdmin:      false,
		IsActive:     true,
	}

	if err := db.DB.Create(&user).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	profile := db.Profile{
		UserID:      user.ID,
		ProfileName: "Main",
		IsKids:      false,
	}
	db.DB.Create(&profile)

	e := election.GetElectionService()
	if e != nil && e.IsCurrentLeader() {
		log.Printf("[Leader] updating...", user.Email)

		// update user and profile to trigger GORM hooks for replication
		e.ExplicitlyReplicate("/user", user)
		e.ExplicitlyReplicate("/profile", profile)
	}

	common.RespondWithSuccess(w, http.StatusCreated, "User registered successfully", user)
}

func Login(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, passwordHash, err := GetUserByEmail(credentials.Email)
	if err != nil {
		common.RespondWithError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	if !CheckPassword(credentials.Password, passwordHash) {
		common.RespondWithError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	now := time.Now()
	db.DB.Model(&user).Update("last_login", now)
	user.LastLogin = &now

	e := election.GetElectionService()
	if e != nil && e.IsCurrentLeader() {

		e.ExplicitlyReplicate("/user", user)
	}

	token, err := GenerateToken(user.ID)
	if err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Login successful", map[string]interface{}{
		"user":  user,
		"token": token,
	})
}
