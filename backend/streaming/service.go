package streaming

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/patel-mann/notflix/backend/db"
)

func getMediasPath() string {
	path := os.Getenv("MEDIAS_PATH")
	if path == "" {
		return "./data"
	}
	return path
}

func ServeThumbnail(w http.ResponseWriter, thumbnailPath string) {
	filePath := filepath.Join(getMediasPath(), thumbnailPath)

	realPath, err := filepath.EvalSymlinks(filePath)
	if err != nil {
		log.Println("Thumbnail not found:", filePath, err)
		http.NotFound(w, nil)
		return
	}

	info, err := os.Stat(realPath)
	if err != nil {
		log.Println("Thumbnail stat error:", err)
		http.NotFound(w, nil)
		return
	}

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

	file, err := os.Open(realPath)
	if err != nil {
		log.Println("Thumbnail open error:", err)
		http.NotFound(w, nil)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))

	_, err = io.Copy(w, file)
	if err != nil {
		log.Println("Error serving thumbnail:", err)
	}
}

func ServeVideo(w http.ResponseWriter, r *http.Request, videoURL string) {
	filePath := filepath.Join(getMediasPath(), videoURL)

	realPath, err := filepath.EvalSymlinks(filePath)
	if err != nil {
		log.Println("Video file not found:", filePath, err)
		http.NotFound(w, r)
		return
	}

	info, err := os.Stat(realPath)
	if err != nil {
		log.Println("Video stat error:", err)
		http.NotFound(w, r)
		return
	}

	file, err := os.Open(realPath)
	if err != nil {
		log.Println("Video open error:", err)
		http.NotFound(w, r)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))

	_, err = io.Copy(w, file)
	if err != nil {
		log.Println("Error serving video:", err)
	}
}

func GetVideoURL(contentID string) (string, error) {
	var content db.Content
	err := db.DB.Select("video_url").First(&content, contentID).Error
	if err != nil {
		return "", err
	}
	return content.VideoURL, nil
}
