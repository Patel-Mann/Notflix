package utils

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/patel-mann/notflix/internal/models"
)

var DB *sql.DB

func InitDB() {
	var err error
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbUser := getEnv("DB_USER", "notflix_user")
	dbPassword := getEnv("DB_PASSWORD", "notflix1234")
	dbName := getEnv("DB_NAME", "notflix")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Printf("Database connected successfully to %s:%s/%s", dbHost, dbPort, dbName)
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}

func GetAllContent(limit int) ([]models.Content, error) {
	query := "SELECT id, title, description, type, release_year, rating, imdb_rating, thumbnail_url, video_url, trailer_url, is_featured, view_count FROM content ORDER BY view_count DESC LIMIT ?"

	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanContentRows(rows)
}

func GetContentByFilter(filter string) ([]models.Content, error) {
	var query string
	var rows *sql.Rows
	var err error

	if filter == "featured" {
		query = "SELECT id, title, description, type, release_year, rating, imdb_rating, thumbnail_url, video_url, trailer_url, is_featured, view_count FROM content WHERE is_featured = 1"
		rows, err = DB.Query(query)
	} else if filter == "movie" || filter == "series" {
		query = "SELECT id, title, description, type, release_year, rating, imdb_rating, thumbnail_url, video_url, trailer_url, is_featured, view_count FROM content WHERE type = ?"
		rows, err = DB.Query(query, filter)
	} else {
		return GetAllContent(100)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanContentRows(rows)
}

func GetContentByID(id string) (*models.Content, error) {
	var c models.Content
	var thumbnailURL, videoURL, trailerURL sql.NullString
	var rating sql.NullString
	var imdbRating sql.NullFloat64

	err := DB.QueryRow("SELECT id, title, description, type, release_year, rating, imdb_rating, thumbnail_url, video_url, trailer_url, is_featured, view_count FROM content WHERE id = ?", id).
		Scan(&c.ID, &c.Title, &c.Description, &c.Type, &c.ReleaseYear, &rating, &imdbRating, &thumbnailURL, &videoURL, &trailerURL, &c.IsFeatured, &c.ViewCount)

	if err != nil {
		return nil, err
	}

	if thumbnailURL.Valid {
		c.ThumbnailURL = thumbnailURL.String
	}
	if videoURL.Valid {
		c.VideoURL = videoURL.String
	}
	if trailerURL.Valid {
		c.TrailerURL = trailerURL.String
	}
	if rating.Valid {
		c.Rating = rating.String
	}
	if imdbRating.Valid {
		c.IMDBRating = imdbRating.Float64
	}

	return &c, nil
}

func GetVideoURL(contentID string) (string, error) {
	var videoURL string
	err := DB.QueryRow("SELECT video_url FROM content WHERE id = ?", contentID).Scan(&videoURL)
	return videoURL, err
}

func IncrementViewCount(id string) error {
	_, err := DB.Exec("UPDATE content SET view_count = view_count + 1 WHERE id = ?", id)
	return err
}

func SearchContent(query string) ([]models.Content, error) {
	rows, err := DB.Query("SELECT id, title, description, type, release_year, rating, imdb_rating, thumbnail_url, video_url, trailer_url, is_featured, view_count FROM content WHERE MATCH(title, description) AGAINST(? IN NATURAL LANGUAGE MODE)", query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanContentRows(rows)
}

func GetUserByEmail(email string) (*models.User, string, error) {
	var user models.User
	var passwordHash string

	err := DB.QueryRow("SELECT id, email, password_hash, full_name, is_admin, subscription_type FROM users WHERE email = ?", email).
		Scan(&user.ID, &user.Email, &passwordHash, &user.FullName, &user.IsAdmin, &user.SubscriptionType)

	if err != nil {
		return nil, "", err
	}

	return &user, passwordHash, nil
}

func UpdateLastLogin(userID int) error {
	_, err := DB.Exec("UPDATE users SET last_login = NOW() WHERE id = ?", userID)
	return err
}

func scanContentRows(rows *sql.Rows) ([]models.Content, error) {
	var content []models.Content

	for rows.Next() {
		var c models.Content
		var thumbnailURL, videoURL, trailerURL sql.NullString
		var rating sql.NullString
		var imdbRating sql.NullFloat64

		err := rows.Scan(&c.ID, &c.Title, &c.Description, &c.Type, &c.ReleaseYear, &rating, &imdbRating, &thumbnailURL, &videoURL, &trailerURL, &c.IsFeatured, &c.ViewCount)
		if err != nil {
			log.Println("Scan error:", err)
			continue
		}

		if thumbnailURL.Valid {
			c.ThumbnailURL = "/thumbnail/" + thumbnailURL.String
		}
		if videoURL.Valid {
			c.VideoURL = videoURL.String
		}
		if trailerURL.Valid {
			c.TrailerURL = trailerURL.String
		}
		if rating.Valid {
			c.Rating = rating.String
		}
		if imdbRating.Valid {
			c.IMDBRating = imdbRating.Float64
		}

		content = append(content, c)
	}

	return content, nil
}
