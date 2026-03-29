package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/patel-mann/notflix/backend/common"
	"github.com/patel-mann/notflix/backend/db"
	"github.com/patel-mann/notflix/backend/replication"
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

	if err := replication.ReplicateIfLeader(replication.OpInsert, "users", map[string]interface{}{
		"id":            user.ID,
		"email":         user.Email,
		"password_hash": user.PasswordHash,
		"full_name":     user.FullName,
		"is_admin":      user.IsAdmin,
		"is_active":     user.IsActive,
		"created_at":    user.CreatedAt,
	}); err != nil {
		db.DB.Delete(&db.User{}, user.ID)
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}

	profile := db.Profile{
		UserID:      user.ID,
		ProfileName: "Main",
		IsKids:      false,
	}
	if err := db.DB.Create(&profile).Error; err != nil {
		_ = replication.ReplicateIfLeader(replication.OpDelete, "users", map[string]uint{"id": user.ID})
		db.DB.Delete(&db.User{}, user.ID)
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to create default profile")
		return
	}

	if err := replication.ReplicateIfLeader(replication.OpInsert, "profiles", profile); err != nil {
		_ = replication.ReplicateIfLeader(replication.OpDelete, "users", map[string]uint{"id": user.ID})
		db.DB.Delete(&db.Profile{}, profile.ID)
		db.DB.Delete(&db.User{}, user.ID)
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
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

	db.DB.Model(&user).Update("last_login", time.Now())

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
