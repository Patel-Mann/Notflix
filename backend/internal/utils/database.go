package utils

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/patel-mann/notflix/backend/internal/models"
)

var DB *gorm.DB

func InitDB() {
	var err error
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbUser := getEnv("DB_USER", "notflix_user")
	dbPassword := getEnv("DB_PASSWORD", "notflix1234")
	dbName := getEnv("DB_NAME", "notflix")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatal("Failed to get database instance:", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	log.Printf("Database connected successfully to %s:%s/%s", dbHost, dbPort, dbName)
}

func CloseDB() {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func GetAllContent(limit int) ([]models.Content, error) {
	var content []models.Content
	err := DB.Preload("Genres").Order("view_count DESC").Limit(limit).Find(&content).Error
	return content, err
}

func GetContentByFilter(filter string) ([]models.Content, error) {
	var content []models.Content
	var err error

	query := DB.Preload("Genres")

	switch filter {
	case "featured":
		err = query.Where("is_featured = ?", true).Find(&content).Error
	case "movie":
		err = query.Where("type = ?", "movie").Find(&content).Error
	case "series":
		err = query.Where("type = ?", "series").Find(&content).Error
	default:
		return GetAllContent(100)
	}

	return content, err
}

func GetContentByID(id string) (*models.Content, error) {
	var content models.Content
	err := DB.Preload("Genres").First(&content, id).Error
	if err != nil {
		return nil, err
	}
	return &content, nil
}

func GetVideoURL(contentID string) (string, error) {
	var content models.Content
	err := DB.Select("video_url").First(&content, contentID).Error
	if err != nil {
		return "", err
	}
	return content.VideoURL, nil
}

func IncrementViewCount(id string) error {
	return DB.Model(&models.Content{}).Where("id = ?", id).Update("view_count", gorm.Expr("view_count + ?", 1)).Error
}

func SearchContent(query string) ([]models.Content, error) {
	var content []models.Content
	err := DB.Where("MATCH(title, description) AGAINST(? IN NATURAL LANGUAGE MODE)", query).Find(&content).Error
	return content, err
}

func GetUserByEmail(email string) (*models.User, string, error) {
	var user models.User
	err := DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, "", err
	}
	return &user, user.PasswordHash, nil
}

func UpdateLastLogin(userID uint) error {
	return DB.Model(&models.User{}).Where("id = ?", userID).Update("last_login", gorm.Expr("NOW()")).Error
}
