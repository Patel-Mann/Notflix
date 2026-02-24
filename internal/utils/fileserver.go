package utils

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func ServeThumbnail(w http.ResponseWriter, thumbnailPath string) {
	filePath := filepath.Join("Data", thumbnailPath)

	file, err := os.Open(filePath)
	if err != nil {
		log.Println("Thumbnail not found:", filePath)
		http.NotFound(w, nil)
		return
	}
	defer file.Close()

	// Determine content type based on file extension
	ext := strings.ToLower(filepath.Ext(filePath))
	contentType := "image/jpeg"
	switch ext {
	case ".png":
		contentType = "image/png"
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".webp":
		contentType = "image/webp"
	case ".gif":
		contentType = "image/gif"
	}

	fileInfo, err := file.Stat()
	if err != nil {
		http.Error(w, "File error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	http.ServeContent(w, nil, filepath.Base(filePath), fileInfo.ModTime(), file)
}

func ServeVideo(w http.ResponseWriter, r *http.Request, videoURL string) {
	filePath := filepath.Join("Data", videoURL)

	file, err := os.Open(filePath)
	if err != nil {
		log.Println("Video file not found:", filePath)
		http.NotFound(w, r)
		return
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		http.Error(w, "File error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Accept-Ranges", "bytes")
	http.ServeContent(w, r, "video.mp4", fileInfo.ModTime(), file)
}
