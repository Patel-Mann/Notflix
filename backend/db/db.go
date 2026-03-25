package db

import (
	"log"
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	var err error
	dbPath := getEnv("DB_PATH", "./notflix.db")

	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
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

	log.Printf("Database connected successfully: %s", dbPath)

	DB.AutoMigrate(&User{}, &Profile{}, &Genre{}, &Content{}, &ContentGenre{}, &WatchHistory{}, &Favorite{})

	seedData()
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

	content := Content{
		Title:           "Agent 327: Operation Barbershop",
		Description:     "Agent 327 is sent to a clandestine rendezvous in Rotterdam, Netherlands. After an altercation with an assassin, a routine mission becomes a matter of life and death.",
		Type:            "movie",
		ReleaseYear:     intPtr(2007),
		DurationMinutes: intPtr(4),
		Rating:          "R",
		IMDBRating:      floatPtr(8.1),
		ThumbnailURL:    "Agent_327_Operation_Barbershop/Agent_327_Operation_Barbershop.jpg",
		VideoURL:        "Agent_327_Operation_Barbershop/Agent_327_Operation_Barbershop.mp4",
		IsFeatured:      true,
	}
	DB.Create(&content)

	DB.Create(&ContentGenre{ContentID: content.ID, GenreID: 9})

	log.Println("Database seeded with initial data")
}

func intPtr(i int) *int {
	return &i
}

func floatPtr(f float64) *float64 {
	return &f
}
