package metadata

import (
	"github.com/patel-mann/notflix/backend/db"
	"gorm.io/gorm"
)

func GetAllContentDB(limit int) ([]db.Content, error) {
	var content []db.Content
	err := db.DB.Preload("Genres").Order("view_count DESC").Limit(limit).Find(&content).Error
	return content, err
}

func GetContentByFilter(filter string) ([]db.Content, error) {
	var content []db.Content
	var err error

	query := db.DB.Preload("Genres")

	switch filter {
	case "featured":
		err = query.Where("is_featured = ?", true).Find(&content).Error
	case "movie":
		err = query.Where("type = ?", "movie").Find(&content).Error
	case "series":
		err = query.Where("type = ?", "series").Find(&content).Error
	default:
		return GetAllContentDB(100)
	}

	return content, err
}

func GetContentByIDDB(id string) (*db.Content, error) {
	var content db.Content
	err := db.DB.Preload("Genres").First(&content, id).Error
	if err != nil {
		return nil, err
	}
	return &content, nil
}

func IncrementViewCountDB(id string) error {
	return db.DB.Model(&db.Content{}).Where("id = ?", id).Update("view_count", gorm.Expr("view_count + ?", 1)).Error
}

func SearchContentDB(query string) ([]db.Content, error) {
	var content []db.Content
	err := db.DB.Where("MATCH(title, description) AGAINST(? IN NATURAL LANGUAGE MODE)", query).Find(&content).Error
	return content, err
}

func GetVideoURL(contentID string) (string, error) {
	var content db.Content
	err := db.DB.Select("video_url").First(&content, contentID).Error
	if err != nil {
		return "", err
	}
	return content.VideoURL, nil
}
