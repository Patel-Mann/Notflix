package handlers

import (
	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/internal/utils"
	"net/http"
)

// StreamVideo streams a video file
func StreamVideo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	videoURL, err := utils.GetVideoURL(id)
	if err != nil {
		RespondWithError(w, http.StatusNotFound, "Video not found")
		return
	}

	utils.ServeVideo(w, r, videoURL)
}

// ServeThumbnail serves a thumbnail image
func ServeThumbnail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	thumbnailPath := vars["path"]
	utils.ServeThumbnail(w, thumbnailPath)
}
