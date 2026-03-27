package streaming

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/patel-mann/notflix/backend/common"
)

func StreamVideo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	videoURL, err := GetVideoURL(id)
	if err != nil {
		common.RespondWithError(w, http.StatusNotFound, "Video not found")
		return
	}

	ServeVideo(w, r, videoURL)
}

func ServeThumbnailImage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	thumbnailPath := vars["path"]
	ServeThumbnail(w, thumbnailPath)
}
