package handlers

import (
	"net/http"

	"github.com/patel-mann/notflix/backend/internal/models"
	"github.com/patel-mann/notflix/backend/internal/utils"
)

// SearchContent searches for content by title or description
func SearchContent(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		RespondWithError(w, http.StatusBadRequest, "Search query required")
		return
	}

	content, err := utils.SearchContent(query)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Search failed")
		return
	}

	// Convert to list item to exclude video_url and trailer_url
	list := make([]ContentListItem, len(content))
	for i, c := range content {
		list[i] = ContentListItem{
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

	RespondWithSuccess(w, http.StatusOK, "", list)
}

// GetStats retrieves application statistics
func GetStats(w http.ResponseWriter, r *http.Request) {
	var totalUsers, totalContent, totalViews, totalMovies, totalSeries int64

	utils.DB.Model(&models.User{}).Count(&totalUsers)
	utils.DB.Model(&models.Content{}).Count(&totalContent)
	utils.DB.Model(&models.Content{}).Select("COALESCE(SUM(view_count), 0)").Row().Scan(&totalViews)
	utils.DB.Model(&models.Content{}).Where("type = ?", "movie").Count(&totalMovies)
	utils.DB.Model(&models.Content{}).Where("type = ?", "series").Count(&totalSeries)

	RespondWithSuccess(w, http.StatusOK, "", map[string]interface{}{
		"total_users":   totalUsers,
		"total_content": totalContent,
		"total_views":   totalViews,
		"total_movies":  totalMovies,
		"total_series":  totalSeries,
	})
}
