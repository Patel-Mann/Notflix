package db

import (
	"os"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/patel-mann/notflix/backend/common"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var log *common.Logger

func init() {
	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		nodeID = "db"
	}
	log = common.NewLogger(nodeID)
}

var DB *gorm.DB

func InitDB() {
	dbPath := getEnv("DB_PATH", "./notflix.db")

	maxAttempts := 10
	initialBackoff := 2 * time.Second
	maxBackoff := 30 * time.Second

	var err error
	var db *gorm.DB

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err = gorm.Open(sqlite.Open(dbPath+"?_busy_timeout=30000&_journal_mode=WAL"), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
		if err == nil {
			DB = db
			break
		}

		if attempt == maxAttempts {
			log.Errorf("Failed to connect to database after %d attempts: %v", maxAttempts, err)
		}

		backoff := initialBackoff * time.Duration(attempt)
		if backoff > maxBackoff {
			backoff = maxBackoff
		}

		log.Infof("Database connection attempt %d/%d failed: %v. Retrying in %v...",
			attempt, maxAttempts, err, backoff)
		time.Sleep(backoff)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Errorf("Failed to get database instance: %v", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	log.Infof("Database connected successfully: %s", dbPath)

	DB.AutoMigrate(&User{}, &Profile{}, &Genre{}, &Content{}, &ContentGenre{}, &WatchHistory{}, &Favorite{}, &ReplicationLogEntry{}, &ClusterState{})

	initClusterState()
	seedData()
}

func initClusterState() {
	var cs ClusterState
	if err := DB.Where("id = ?", 1).FirstOrCreate(&cs, ClusterState{ID: 1}).Error; err != nil {
		log.Infof("cluster_state init: %v", err)
	}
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

func seedData() {
	var count int64
	DB.Model(&Genre{}).Count(&count)
	if count > 0 {
		return
	}

	genres := []Genre{
		{Name: "Action", Slug: "action", Description: "High-energy films with intense sequences"},
		{Name: "Comedy", Slug: "comedy", Description: "Light-hearted and humorous content"},
		{Name: "Drama", Slug: "drama", Description: "Serious and emotional storytelling"},
		{Name: "Horror", Slug: "horror", Description: "Scary and suspenseful content"},
		{Name: "Sci-Fi", Slug: "sci-fi", Description: "Science fiction and futuristic themes"},
		{Name: "Romance", Slug: "romance", Description: "Love stories and relationships"},
		{Name: "Thriller", Slug: "thriller", Description: "Suspenseful and tension-filled content"},
		{Name: "Documentary", Slug: "documentary", Description: "Non-fiction educational content"},
		{Name: "Animation", Slug: "animation", Description: "Animated films and series"},
		{Name: "Crime", Slug: "crime", Description: "Crime-related stories and investigations"},
		{Name: "Fantasy", Slug: "fantasy", Description: "Magical and imaginative worlds"},
		{Name: "Adventure", Slug: "adventure", Description: "Exciting journeys and quests"},
	}
	DB.Create(&genres)

	movies := []Content{
		{
			Title:           "Agent 327: Operation Barbershop",
			Description:     "Agent 327 is sent to a clandestine rendezvous in Rotterdam, Netherlands. After an altercation with an assassin, a routine mission becomes a matter of life or death.",
			Type:            "movie",
			ReleaseYear:     intPtr(2007),
			DurationMinutes: intPtr(4),
			Rating:          "R",
			IMDBRating:      floatPtr(8.1),
			ThumbnailURL:    "Agent_327_Operation_Barbershop/Agent_327_Operation_Barbershop_thumbnail.jpg",
			FeatureImageURL: "Agent_327_Operation_Barbershop/Agent_327_Operation_Barbershop_feature.jpg",
			VideoURL:        "Agent_327_Operation_Barbershop/Agent_327_Operation_Barbershop.mp4",
			IsFeatured:      true,
		},
		{
			Title:           "WING IT!",
			Description:     "Three best friends share a dream of flying, but their lives on the ground seem to pull them apart. A heartwarming animated short about friendship and following your dreams.",
			Type:            "movie",
			ReleaseYear:     intPtr(2015),
			DurationMinutes: intPtr(5),
			Rating:          "PG",
			IMDBRating:      floatPtr(7.5),
			ThumbnailURL:    "Wing_It/WING_IT!_thumbnail.jpg",
			FeatureImageURL: "Wing_It/WING_IT!_feature.jpg",
			VideoURL:        "Wing_It/WING IT! - Blender Open Movie.mp4",
			IsFeatured:      true,
		},
		{
			Title:           "The Ocean Maker",
			Description:     "In a world where all land has sunken beneath the endless waves, a young woman fights to protect the last remaining seed of life on Earth.",
			Type:            "movie",
			ReleaseYear:     intPtr(2014),
			DurationMinutes: intPtr(8),
			Rating:          "PG",
			IMDBRating:      floatPtr(8.3),
			ThumbnailURL:    "The_Ocean_Maker/The_Ocean_Maker_thumbnail.jpg",
			FeatureImageURL: "The_Ocean_Maker/The_Ocean_Maker_feature.jpg",
			VideoURL:        "The_Ocean_Maker/The Ocean Maker by Lucas Martell & Mighty Coconut.mp4",
			IsFeatured:      true,
		},
		{
			Title:           "Spring",
			Description:     "A story about a Scottish deerhound, a llama, and a farmer who must work together to bring spring to their valley.",
			Type:            "movie",
			ReleaseYear:     intPtr(2019),
			DurationMinutes: intPtr(9),
			Rating:          "G",
			IMDBRating:      floatPtr(8.4),
			ThumbnailURL:    "Spring/Spring_thumbnail.jpg",
			FeatureImageURL: "Spring/Spring_feature.jpg",
			VideoURL:        "Spring/Spring - Blender Open Movie.mp4",
			IsFeatured:      true,
		},
		{
			Title:           "Le Gouffre",
			Description:     "Two brothers venture into an abyss to rescue a drowning woman, discovering wonders and dangers in the depths below.",
			Type:            "movie",
			ReleaseYear:     intPtr(2014),
			DurationMinutes: intPtr(5),
			Rating:          "PG",
			IMDBRating:      floatPtr(8.2),
			ThumbnailURL:    "Le_Gouffre/Le_Gouffre_thumbnail.jpg",
			FeatureImageURL: "Le_Gouffre/Le_Gouffre_feature.jpg",
			VideoURL:        "Le_Gouffre/Le Gouffre by Lightning Boy Studio.mp4",
			IsFeatured:      false,
		},
		{
			Title:           "Chateau de Sable",
			Description:     "A sand castle builder defends his masterpiece against the rising tide with extraordinary determination and creativity.",
			Type:            "movie",
			ReleaseYear:     intPtr(2016),
			DurationMinutes: intPtr(6),
			Rating:          "G",
			IMDBRating:      floatPtr(7.8),
			ThumbnailURL:    "Chateau_de_Sable/Chateau_de_Sable_thumbnail.jpg",
			FeatureImageURL: "Chateau_de_Sable/Chateau_de_Sable_feature.jpg",
			VideoURL:        "Chateau_de_Sable/Chateau de Sable (Sand Castle) by ESMA.mp4",
			IsFeatured:      false,
		},
	}

	for _, movie := range movies {
		DB.Create(&movie)
		DB.Create(&ContentGenre{ContentID: movie.ID, GenreID: 9})
	}

	log.Infof("Database seeded with initial data")
}

func intPtr(i int) *int {
	return &i
}

func floatPtr(f float64) *float64 {
	return &f
}
