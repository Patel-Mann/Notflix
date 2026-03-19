package db

import (
	"time"
)

type User struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Email        string     `gorm:"uniqueIndex;size:255;not null" json:"email"`
	PasswordHash string     `gorm:"column:password_hash;size:255;not null" json:"-"`
	FullName     string     `gorm:"size:100;not null" json:"full_name"`
	IsAdmin      bool       `gorm:"default:false" json:"is_admin"`
	IsActive     bool       `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time  `json:"created_at"`
	LastLogin    *time.Time `json:"last_login"`
	Profiles     []Profile  `gorm:"foreignKey:UserID" json:"profiles,omitempty"`
}

func (User) TableName() string {
	return "users"
}

type Profile struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	ProfileName string    `gorm:"size:50;not null" json:"profile_name"`
	AvatarURL   string    `gorm:"size:255" json:"avatar_url"`
	IsKids      bool      `gorm:"default:false" json:"is_kids"`
	CreatedAt   time.Time `json:"created_at"`
	User        User      `gorm:"foreignKey:UserID" json:"-"`
}

func (Profile) TableName() string {
	return "profiles"
}

type Genre struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"uniqueIndex;size:50;not null" json:"name"`
	Slug        string `gorm:"uniqueIndex;size:50;not null" json:"slug"`
	Description string `gorm:"type:text" json:"description"`
}

func (Genre) TableName() string {
	return "genres"
}

type Content struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Title           string         `gorm:"size:255;not null" json:"title"`
	Description     string         `gorm:"type:text" json:"description"`
	Type            string         `gorm:"type:enum('movie','series');not null" json:"type"`
	ReleaseYear     *int           `json:"release_year"`
	DurationMinutes *int           `json:"duration_minutes"`
	Rating          string         `gorm:"size:10" json:"rating"`
	IMDBRating      *float64       `gorm:"type:decimal(3,1)" json:"imdb_rating"`
	ThumbnailURL    string         `gorm:"size:255" json:"thumbnail_url"`
	VideoURL        string         `gorm:"size:255" json:"video_url"`
	TrailerURL      string         `gorm:"size:255" json:"trailer_url"`
	IsFeatured      bool           `gorm:"default:false" json:"is_featured"`
	ViewCount       int            `gorm:"default:0" json:"view_count"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	Genres          []Genre        `gorm:"many2many:content_genres;" json:"genres,omitempty"`
	ContentGenres   []ContentGenre `gorm:"foreignKey:ContentID" json:"-"`
}

func (Content) TableName() string {
	return "content"
}

type ContentGenre struct {
	ContentID uint    `gorm:"primaryKey" json:"content_id"`
	GenreID   uint    `gorm:"primaryKey" json:"genre_id"`
	Content   Content `gorm:"foreignKey:ContentID" json:"-"`
	Genre     Genre   `gorm:"foreignKey:GenreID" json:"-"`
}

func (ContentGenre) TableName() string {
	return "content_genres"
}

type Season struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ContentID    uint      `gorm:"index;not null" json:"content_id"`
	SeasonNumber int       `gorm:"not null" json:"season_number"`
	Title        string    `gorm:"size:255" json:"title"`
	ReleaseYear  *int      `json:"release_year"`
	CreatedAt    time.Time `json:"created_at"`
	Content      Content   `gorm:"foreignKey:ContentID" json:"-"`
	Episodes     []Episode `gorm:"foreignKey:SeasonID" json:"episodes,omitempty"`
}

func (Season) TableName() string {
	return "seasons"
}

type Episode struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	SeasonID        uint       `gorm:"index;not null" json:"season_id"`
	EpisodeNumber   int        `gorm:"not null" json:"episode_number"`
	Title           string     `gorm:"size:255;not null" json:"title"`
	Description     string     `gorm:"type:text" json:"description"`
	DurationMinutes *int       `json:"duration_minutes"`
	VideoURL        string     `gorm:"size:255" json:"video_url"`
	ThumbnailURL    string     `gorm:"size:255" json:"thumbnail_url"`
	ReleaseDate     *time.Time `json:"release_date"`
	CreatedAt       time.Time  `json:"created_at"`
	Season          Season     `gorm:"foreignKey:SeasonID" json:"-"`
}

func (Episode) TableName() string {
	return "episodes"
}

type WatchHistory struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ProfileID       uint      `gorm:"index;not null" json:"profile_id"`
	ContentID       uint      `gorm:"index;not null" json:"content_id"`
	EpisodeID       *uint     `json:"episode_id"`
	ProgressSeconds int       `gorm:"default:0" json:"progress_seconds"`
	Completed       bool      `gorm:"default:false" json:"completed"`
	LastWatched     time.Time `json:"last_watched"`
	Profile         Profile   `gorm:"foreignKey:ProfileID" json:"-"`
	Content         Content   `gorm:"foreignKey:ContentID" json:"-"`
	Episode         *Episode  `gorm:"foreignKey:EpisodeID" json:"-"`
}

func (WatchHistory) TableName() string {
	return "watch_history"
}

type Favorite struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProfileID uint      `gorm:"index;not null" json:"profile_id"`
	ContentID uint      `gorm:"index;not null" json:"content_id"`
	AddedAt   time.Time `json:"added_at"`
	Profile   Profile   `gorm:"foreignKey:ProfileID" json:"-"`
	Content   Content   `gorm:"foreignKey:ContentID" json:"-"`
}

func (Favorite) TableName() string {
	return "favorites"
}

type ContentListItem struct {
	ID              uint     `json:"id"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Type            string   `json:"type"`
	ReleaseYear     *int     `json:"release_year"`
	DurationMinutes *int     `json:"duration_minutes"`
	Rating          string   `json:"rating"`
	IMDBRating      *float64 `json:"imdb_rating"`
	ThumbnailURL    string   `json:"thumbnail_url"`
	IsFeatured      bool     `json:"is_featured"`
	ViewCount       int      `json:"view_count"`
	Genres          []Genre  `json:"genres"`
}
