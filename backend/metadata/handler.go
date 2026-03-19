package metadata

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/common"
	"github.com/patel-mann/notflix/backend/db"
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
	case "series":
		query = query.Where("type = ?", "series")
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

	if req.Title == "" || req.Type == "" {
		common.RespondWithError(w, http.StatusBadRequest, "Title and type are required")
		return
	}

	content := db.Content{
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

	if err := db.DB.Create(&content).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to create content")
		return
	}

	if len(req.GenreIDs) > 0 {
		for _, genreID := range req.GenreIDs {
			cg := db.ContentGenre{ContentID: content.ID, GenreID: genreID}
			db.DB.Create(&cg)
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

	if err := db.DB.Model(&db.Content{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update content")
		return
	}

	if len(req.GenreIDs) > 0 {
		db.DB.Where("content_id = ?", id).Delete(&db.ContentGenre{})
		for _, genreID := range req.GenreIDs {
			cg := db.ContentGenre{ContentID: uint(id), GenreID: genreID}
			db.DB.Create(&cg)
		}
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

	if err := db.DB.Delete(&db.Content{}, id).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to delete content")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Content deleted", nil)
}

func IncrementViewCount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if err := IncrementViewCountDB(id); err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update view count")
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

	if err := db.DB.Model(&db.Genre{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update genre")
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

	if err := db.DB.Delete(&db.Genre{}, id).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to delete genre")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Genre deleted", nil)
}

func GetSeasons(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentID, err := strconv.ParseUint(vars["contentId"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	var seasons []db.Season
	if err := db.DB.Where("content_id = ?", contentID).Preload("Episodes").Find(&seasons).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to get seasons")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "", seasons)
}

func CreateSeason(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentID, err := strconv.ParseUint(vars["contentId"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	var req struct {
		SeasonNumber int    `json:"season_number"`
		Title        string `json:"title"`
		ReleaseYear  *int   `json:"release_year"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	season := db.Season{
		ContentID:    uint(contentID),
		SeasonNumber: req.SeasonNumber,
		Title:        req.Title,
		ReleaseYear:  req.ReleaseYear,
	}

	if err := db.DB.Create(&season).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to create season")
		return
	}

	common.RespondWithSuccess(w, http.StatusCreated, "Season created", season)
}

func UpdateSeason(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid season ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := db.DB.Model(&db.Season{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update season")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Season updated", nil)
}

func DeleteSeason(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid season ID")
		return
	}

	if err := db.DB.Delete(&db.Season{}, id).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to delete season")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Season deleted", nil)
}

func GetEpisodes(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	seasonID, err := strconv.ParseUint(vars["seasonId"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid season ID")
		return
	}

	var episodes []db.Episode
	if err := db.DB.Where("season_id = ?", seasonID).Find(&episodes).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to get episodes")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "", episodes)
}

func CreateEpisode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	seasonID, err := strconv.ParseUint(vars["seasonId"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid season ID")
		return
	}

	var episode db.Episode
	if err := json.NewDecoder(r.Body).Decode(&episode); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if episode.Title == "" || episode.EpisodeNumber == 0 {
		common.RespondWithError(w, http.StatusBadRequest, "Title and episode number are required")
		return
	}

	episode.SeasonID = uint(seasonID)

	if err := db.DB.Create(&episode).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to create episode")
		return
	}

	common.RespondWithSuccess(w, http.StatusCreated, "Episode created", episode)
}

func UpdateEpisode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid episode ID")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := db.DB.Model(&db.Episode{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update episode")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Episode updated", nil)
}

func DeleteEpisode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid episode ID")
		return
	}

	if err := db.DB.Delete(&db.Episode{}, id).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to delete episode")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Episode deleted", nil)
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

	if err := db.DB.Model(&db.User{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update profile")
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

	if err := db.DB.Model(&db.Profile{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to update profile")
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

	if err := db.DB.Delete(&db.Profile{}, id).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to delete profile")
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
	if err := db.DB.Where("profile_id = ?", pid).Preload("Content.Genres").Find(&favorites).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to get favorites")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "", favorites)
}

func RemoveFromFavorites(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid favorite ID")
		return
	}

	if err := db.DB.Delete(&db.Favorite{}, id).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to remove from favorites")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "Removed from favorites", nil)
}

func AddToWatchHistory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProfileID       uint  `json:"profile_id"`
		ContentID       uint  `json:"content_id"`
		EpisodeID       *uint `json:"episode_id"`
		ProgressSeconds int   `json:"progress_seconds"`
		Completed       bool  `json:"completed"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var history db.WatchHistory
	err := db.DB.Where("profile_id = ? AND content_id = ?", req.ProfileID, req.ContentID).First(&history).Error

	if err == nil {
		updates := map[string]interface{}{
			"progress_seconds": req.ProgressSeconds,
			"completed":        req.Completed,
			"last_watched":     time.Now(),
		}
		if req.EpisodeID != nil {
			updates["episode_id"] = *req.EpisodeID
		}
		db.DB.Model(&history).Updates(updates)
		common.RespondWithSuccess(w, http.StatusOK, "Watch history updated", history)
		return
	}

	history = db.WatchHistory{
		ProfileID:       req.ProfileID,
		ContentID:       req.ContentID,
		EpisodeID:       req.EpisodeID,
		ProgressSeconds: req.ProgressSeconds,
		Completed:       req.Completed,
		LastWatched:     time.Now(),
	}

	if err := db.DB.Create(&history).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to add to watch history")
		return
	}

	common.RespondWithSuccess(w, http.StatusCreated, "Added to watch history", history)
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

	var history []db.WatchHistory
	if err := db.DB.Where("profile_id = ?", pid).Preload("Content").Order("last_watched DESC").Limit(20).Find(&history).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to get watch history")
		return
	}

	common.RespondWithSuccess(w, http.StatusOK, "", history)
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

	if err := db.DB.Where("profile_id = ?", pid).Delete(&db.WatchHistory{}).Error; err != nil {
		common.RespondWithError(w, http.StatusInternalServerError, "Failed to clear watch history")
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
	var totalUsers, totalContent, totalViews, totalMovies, totalSeries int64

	db.DB.Model(&db.User{}).Count(&totalUsers)
	db.DB.Model(&db.Content{}).Count(&totalContent)
	db.DB.Model(&db.Content{}).Select("COALESCE(SUM(view_count), 0)").Row().Scan(&totalViews)
	db.DB.Model(&db.Content{}).Where("type = ?", "movie").Count(&totalMovies)
	db.DB.Model(&db.Content{}).Where("type = ?", "series").Count(&totalSeries)

	common.RespondWithSuccess(w, http.StatusOK, "", map[string]interface{}{
		"total_users":   totalUsers,
		"total_content": totalContent,
		"total_views":   totalViews,
		"total_movies":  totalMovies,
		"total_series":  totalSeries,
	})
}
