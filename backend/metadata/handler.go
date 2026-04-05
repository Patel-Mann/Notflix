package metadata

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/common"
	"github.com/patel-mann/notflix/backend/db"
	"github.com/patel-mann/notflix/backend/replication"
	"gorm.io/gorm"
)

func GetAllContent(w http.ResponseWriter, r *http.Request) {
	limit := r.URL.Query().Get("limit")
	offset := r.URL.Query().Get("offset")
	filter := r.URL.Query().Get("filter")

	var content []db.Content
	query := db.DB.Preload("Genres")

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
	}

	query = query.Order("view_count DESC")

	if err := query.Find(&content).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to get content")
		return
	}

	list := make([]db.ContentListItem, len(content))
	for i, c := range content {
		list[i] = db.ContentListItem{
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

	common.RespondWithSuccess(w, http.StatusOK, "", list)
}

func GetContentByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	content, err := GetContentByIDDB(id)
	if err != nil {
		common.RespondWithError(w, http.StatusNotFound, "Content not found")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "", content)
}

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
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Title == "" {
		common.RespondWithError(w, http.StatusBadRequest, "Title is required")
		return
	}

	content := db.Content{
		Title:           req.Title,
		Description:     req.Description,
		Type:            "movie",
		ReleaseYear:     req.ReleaseYear,
		DurationMinutes: req.DurationMinutes,
		Rating:          req.Rating,
		IMDBRating:      req.IMDBRating,
		ThumbnailURL:    req.ThumbnailURL,
		VideoURL:        req.VideoURL,
		TrailerURL:      req.TrailerURL,
		IsFeatured:      req.IsFeatured,
	}

	if err := db.DB.Create(&content).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to create content")
		return
	}

	if err := replication.ReplicateIfLeader(replication.OpInsert, "content", content); err != nil {
		db.DB.Delete(&db.Content{}, content.ID)
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}

	if len(req.GenreIDs) > 0 {
		for _, genreID := range req.GenreIDs {
			cg := db.ContentGenre{ContentID: content.ID, GenreID: genreID}
			if err := db.DB.Create(&cg).Error; err != nil {
				replication.ReplicateIfLeader(replication.OpDelete, "content", map[string]uint{"id": content.ID})
				db.DB.Where("content_id = ?", content.ID).Delete(&db.ContentGenre{})
				db.DB.Delete(&db.Content{}, content.ID)
				common.RespondWithError(w, http.StatusInternalServerError, "Failed to link genres")
				return
			}
			if err := replication.ReplicateIfLeader(replication.OpInsert, "content_genres", cg); err != nil {
				replication.ReplicateIfLeader(replication.OpDelete, "content", map[string]uint{"id": content.ID})
				db.DB.Where("content_id = ?", content.ID).Delete(&db.ContentGenre{})
				db.DB.Delete(&db.Content{}, content.ID)
				if errors.Is(err, replication.ErrReplicationQuorum) {
					common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
					return
				}
				common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
				return
			}
		}
		db.DB.Preload("Genres").First(&content, content.ID)
	}

	common.RespondWithSuccess(w, http.StatusCreated, "Content created", content)
}

func UpdateContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	var req struct {
		Title           string   `json:"title"`
		Description     string   `json:"description"`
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
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	updates := map[string]interface{}{
		"title":            req.Title,
		"description":      req.Description,
		"release_year":     req.ReleaseYear,
		"duration_minutes": req.DurationMinutes,
		"rating":           req.Rating,
		"imdb_rating":      req.IMDBRating,
		"thumbnail_url":    req.ThumbnailURL,
		"video_url":        req.VideoURL,
		"trailer_url":      req.TrailerURL,
		"is_featured":      req.IsFeatured,
	}

	tx := db.DB.Begin()
	if err := tx.Model(&db.Content{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update content")
		return
	}

	if len(req.GenreIDs) > 0 {
		if err := tx.Where("content_id = ?", id).Delete(&db.ContentGenre{}).Error; err != nil {
			tx.Rollback()
			common.RespondWithError(w, http.StatusInternalServerError, "Failed to update content genres")
			return
		}
		for _, genreID := range req.GenreIDs {
			cg := db.ContentGenre{ContentID: uint(id), GenreID: genreID}
			if err := tx.Create(&cg).Error; err != nil {
				tx.Rollback()
				common.RespondWithError(w, http.StatusInternalServerError, "Failed to update content genres")
				return
			}
		}
	}

	replPayload := map[string]interface{}{
		"id":      uint(id),
		"updates": updates,
	}
	if len(req.GenreIDs) > 0 {
		replPayload["genre_ids"] = req.GenreIDs
	}
	if err := replication.ReplicateIfLeader(replication.OpUpdate, "content", replPayload); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit update")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Content updated", nil)
}

func DeleteContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	tx := db.DB.Begin()
	if err := tx.Delete(&db.Content{}, id).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to delete content")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpDelete, "content", map[string]uint{"id": uint(id)}); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit delete")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Content deleted", nil)
}

func IncrementViewCount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	idUint, _ := strconv.ParseUint(id, 10, 32)
	tx := db.DB.Begin()
	if err := tx.Model(&db.Content{}).Where("id = ?", id).Update("view_count", gorm.Expr("view_count + ?", 1)).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update view count")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpUpdate, "content", map[string]interface{}{
		"id":             float64(idUint),
		"increment_view": true,
	}); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit view count")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "View count updated", nil)
}

func GetAllGenres(w http.ResponseWriter, r *http.Request) {
	var genres []db.Genre
	if err := db.DB.Find(&genres).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to get genres")
		return
	}
	common.RespondWithSuccess(w, http.StatusOK, "", genres)
}

func CreateGenre(w http.ResponseWriter, r *http.Request) {
	var genre db.Genre
	if err := json.NewDecoder(r.Body).Decode(&genre); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if genre.Name == "" || genre.Slug == "" {
		common.RespondWithError(w, http.StatusBadRequest, "Name and slug are required")
		return
	}

	if err := db.DB.Create(&genre).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to create genre")
		return
	}

	if err := replication.ReplicateIfLeader(replication.OpInsert, "genres", genre); err != nil {
		db.DB.Delete(&db.Genre{}, genre.ID)
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}

	common.RespondWithSuccess(w, http.StatusCreated, "Genre created", genre)
}

func UpdateGenre(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid genre ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	tx := db.DB.Begin()
	if err := tx.Model(&db.Genre{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update genre")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpUpdate, "genres", map[string]interface{}{
		"id":      uint(id),
		"updates": updates,
	}); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit genre update")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Genre updated", nil)
}

func DeleteGenre(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid genre ID")
		return
	}

	tx := db.DB.Begin()
	if err := tx.Delete(&db.Genre{}, id).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to delete genre")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpDelete, "genres", map[string]uint{"id": uint(id)}); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit genre delete")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Genre deleted", nil)
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var user db.User
	if err := db.DB.Preload("Profiles").First(&user, id).Error; err != nil {
		common.RespondWithError(w, http.StatusNotFound, "User not found")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "", user)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	tx := db.DB.Begin()
	if err := tx.Model(&db.User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update profile")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpUpdate, "users", map[string]interface{}{
		"id":      uint(id),
		"updates": updates,
	}); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit user update")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Profile updated", nil)
}

func CreateProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["userId"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req struct {
		ProfileName string `json:"profile_name"`
		AvatarURL   string `json:"avatar_url"`
		IsKids      bool   `json:"is_kids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	profile := db.Profile{
		UserID:      uint(userID),
		ProfileName: req.ProfileName,
		AvatarURL:   req.AvatarURL,
		IsKids:      req.IsKids,
	}

	if err := db.DB.Create(&profile).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to create profile")
		return
	}

	if err := replication.ReplicateIfLeader(replication.OpInsert, "profiles", profile); err != nil {
		db.DB.Delete(&db.Profile{}, profile.ID)
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}

	common.RespondWithSuccess(w, http.StatusCreated, "Profile created", profile)
}

func GetProfiles(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.ParseUint(vars["userId"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var profiles []db.Profile
	if err := db.DB.Where("user_id = ?", userID).Find(&profiles).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to get profiles")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "", profiles)
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid profile ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	tx := db.DB.Begin()
	if err := tx.Model(&db.Profile{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update profile")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpUpdate, "profiles", map[string]interface{}{
		"id":      uint(id),
		"updates": updates,
	}); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit profile update")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Profile updated", nil)
}

func DeleteProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid profile ID")
		return
	}

	tx := db.DB.Begin()
	if err := tx.Delete(&db.Profile{}, id).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to delete profile")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpDelete, "profiles", map[string]uint{"id": uint(id)}); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit profile delete")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Profile deleted", nil)
}

func AddToFavorites(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProfileID uint `json:"profile_id"`
		ContentID uint `json:"content_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var existing db.Favorite
	if err := db.DB.Where("profile_id = ? AND content_id = ?", req.ProfileID, req.ContentID).First(&existing).Error; err == nil {
		common.RespondWithError(w, http.StatusConflict, "Already in favorites")
		return
	}

	favorite := db.Favorite{
		ProfileID: req.ProfileID,
		ContentID: req.ContentID,
	}

	if err := db.DB.Create(&favorite).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to add to favorites")
		return
	}

	if err := replication.ReplicateIfLeader(replication.OpInsert, "favorites", favorite); err != nil {
		db.DB.Delete(&db.Favorite{}, favorite.ID)
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}

	db.DB.Preload("Content").Preload("Content.Genres").First(&favorite, favorite.ID)
	common.RespondWithSuccess(w, http.StatusCreated, "Added to favorites", favorite)
}

func GetFavorites(w http.ResponseWriter, r *http.Request) {
	profileID := r.URL.Query().Get("profile_id")
	if profileID == "" {
		common.RespondWithError(w, http.StatusBadRequest, "profile_id required")
		return
	}

	pid, err := strconv.ParseUint(profileID, 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "invalid profile_id")
		return
	}

	var favorites []db.Favorite
	if err := db.DB.Where("profile_id = ?", pid).Find(&favorites).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to get favorites")
		return
	}

	type FavoriteWithContent struct {
		ID        uint       `json:"id"`
		ProfileID uint       `json:"profile_id"`
		ContentID uint       `json:"content_id"`
		AddedAt   time.Time  `json:"added_at"`
		Content   db.Content `json:"content"`
	}

	result := make([]FavoriteWithContent, len(favorites))
	for i, f := range favorites {
		result[i] = FavoriteWithContent{
			ID:        f.ID,
			ProfileID: f.ProfileID,
			ContentID: f.ContentID,
			AddedAt:   f.AddedAt,
		}
		db.DB.Preload("Genres").First(&result[i].Content, f.ContentID)
	}

	common.RespondWithSuccess(w, http.StatusOK, "", result)
}

func RemoveFromFavorites(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid favorite ID")
		return
	}

	tx := db.DB.Begin()
	if err := tx.Delete(&db.Favorite{}, id).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to remove from favorites")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpDelete, "favorites", map[string]uint{"id": uint(id)}); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit favorite delete")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Removed from favorites", nil)
}

func AddToWatchHistory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProfileID       uint `json:"profile_id"`
		ContentID       uint `json:"content_id"`
		ProgressSeconds int  `json:"progress_seconds"`
		Completed       bool `json:"completed"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var history db.WatchHistory
	err := db.DB.Where("profile_id = ? AND content_id = ?", req.ProfileID, req.ContentID).First(&history).Error
	if err == nil {
		tx := db.DB.Begin()
		updates := map[string]interface{}{
			"progress_seconds": req.ProgressSeconds,
			"completed":        req.Completed,
			"last_watched":     time.Now(),
		}
		if err := tx.Model(&history).Updates(updates).Error; err != nil {
			tx.Rollback()
			common.RespondWithError(w, http.StatusInternalServerError, "Failed to update watch history")
			return
		}
		if err := replication.ReplicateIfLeader(replication.OpUpdate, "watch_history", map[string]interface{}{
			"profile_id":       req.ProfileID,
			"content_id":       req.ContentID,
			"progress_seconds": req.ProgressSeconds,
			"completed":        req.Completed,
		}); err != nil {
			tx.Rollback()
			if errors.Is(err, replication.ErrReplicationQuorum) {
				common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
				return
			}
			common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
			return
		}
		if err := tx.Commit().Error; err != nil {
			common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit watch history")
			return
		}
		db.DB.Where("profile_id = ? AND content_id = ?", req.ProfileID, req.ContentID).First(&history)
		common.RespondWithSuccess(w, http.StatusOK, "Watch history updated", history)
		return
	}

	history = db.WatchHistory{
		ProfileID:       req.ProfileID,
		ContentID:       req.ContentID,
		ProgressSeconds: req.ProgressSeconds,
		Completed:       req.Completed,
		LastWatched:     time.Now(),
	}

	tx := db.DB.Begin()
	if err := tx.Create(&history).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to add to watch history")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpInsert, "watch_history", history); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit watch history")
		return
	}

	common.RespondWithSuccess(w, http.StatusCreated, "Added to watch history", history)
}

type WatchHistoryWithContent struct {
	ID                uint      `json:"id"`
	ProfileID         uint      `json:"profile_id"`
	ContentID         uint      `json:"content_id"`
	ProgressSeconds   int       `json:"progress_seconds"`
	Completed         bool      `json:"completed"`
	LastWatched       time.Time `json:"last_watched"`
	ContentTitle      string    `json:"content_title"`
	ContentThumbURL   string    `json:"content_thumbnail_url"`
	ContentType       string    `json:"content_type"`
	ContentRating     string    `json:"content_rating"`
	ContentIMDBRating *float64  `json:"content_imdb_rating"`
	ContentYear       *int      `json:"content_release_year"`
	ContentRuntime    *int      `json:"content_duration_minutes"`
}

func GetWatchHistory(w http.ResponseWriter, r *http.Request) {
	profileID := r.URL.Query().Get("profile_id")
	if profileID == "" {
		common.RespondWithError(w, http.StatusBadRequest, "profile_id required")
		return
	}

	pid, err := strconv.ParseUint(profileID, 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "invalid profile_id")
		return
	}

	var results []WatchHistoryWithContent
	if err := db.DB.Table("watch_history").
		Select("watch_history.id, watch_history.profile_id, watch_history.content_id, watch_history.progress_seconds, watch_history.completed, watch_history.last_watched, content.title as content_title, content.thumbnail_url as content_thumb_url, content.type as content_type, content.rating as content_rating, content.imdb_rating as content_imdb_rating, content.release_year as content_year, content.duration_minutes as content_runtime").
		Joins("LEFT JOIN content ON watch_history.content_id = content.id").
		Where("watch_history.profile_id = ?", pid).
		Order("watch_history.last_watched DESC").
		Limit(20).
		Scan(&results).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to get watch history")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "", results)
}

func ClearWatchHistory(w http.ResponseWriter, r *http.Request) {
	profileID := r.URL.Query().Get("profile_id")
	if profileID == "" {
		common.RespondWithError(w, http.StatusBadRequest, "profile_id required")
		return
	}

	pid, err := strconv.ParseUint(profileID, 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "invalid profile_id")
		return
	}

	tx := db.DB.Begin()
	if err := tx.Where("profile_id = ?", pid).Delete(&db.WatchHistory{}).Error; err != nil {
		tx.Rollback()
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to clear watch history")
		return
	}
	if err := replication.ReplicateIfLeader(replication.OpDelete, "watch_history", map[string]interface{}{
		"profile_id":              uint(pid),
		"clear_watch_for_profile": true,
	}); err != nil {
		tx.Rollback()
		if errors.Is(err, replication.ErrReplicationQuorum) {
			common.RespondWithError(w, http.StatusServiceUnavailable, "Cluster replication failed (quorum)")
			return
		}
		common.RespondWithError(w, http.StatusInternalServerError, "Cluster replication failed")
		return
	}
	if err := tx.Commit().Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to commit clear watch history")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Watch history cleared", nil)
}

func Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		common.RespondWithError(w, http.StatusBadRequest, "Search query required")
		return
	}

	content, err := SearchContentDB(query)
	if err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Search failed")
		return
	}

	list := make([]db.ContentListItem, len(content))
	for i, c := range content {
		list[i] = db.ContentListItem{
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

	common.RespondWithSuccess(w, http.StatusOK, "", list)
}

func GetStats(w http.ResponseWriter, r *http.Request) {
	var totalUsers, totalContent, totalViews, totalMovies int64

	db.DB.Model(&db.User{}).Count(&totalUsers)
	db.DB.Model(&db.Content{}).Count(&totalContent)
	db.DB.Model(&db.Content{}).Select("COALESCE(SUM(view_count), 0)").Row().Scan(&totalViews)
	db.DB.Model(&db.Content{}).Where("type = ?", "movie").Count(&totalMovies)

	common.RespondWithSuccess(w, http.StatusOK, "", map[string]interface{}{
		"total_users":   totalUsers,
		"total_content": totalContent,
		"total_views":   totalViews,
		"total_movies":  totalMovies,
	})
}
