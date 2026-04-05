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
	Type            string         `gorm:"type:text;not null" json:"type"`
	ReleaseYear     *int           `json:"release_year"`
	DurationMinutes *int           `json:"duration_minutes"`
	Rating          string         `gorm:"size:10" json:"rating"`
	IMDBRating      *float64       `gorm:"type:decimal(3,1)" json:"imdb_rating"`
	ThumbnailURL    string         `gorm:"size:255" json:"thumbnail_url"`
	FeatureImageURL string         `gorm:"size:255" json:"feature_image_url"`
	VideoURL        string         `gorm:"size:255" json:"video_url"`
	TrailerURL      string         `gorm:"size:255" json:"trailer_url"`
	IsFeatured      bool           `gorm:"default:false" json:"is_featured"`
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

type WatchHistory struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ProfileID       uint      `gorm:"index;not null" json:"profile_id"`
	ContentID       uint      `gorm:"index;not null" json:"content_id"`
	ProgressSeconds int       `gorm:"default:0" json:"progress_seconds"`
	Completed       bool      `gorm:"default:false" json:"completed"`
	LastWatched     time.Time `json:"last_watched"`
	Profile         Profile   `gorm:"foreignKey:ProfileID" json:"-"`
	Content         Content   `gorm:"foreignKey:ContentID;references:ID" json:"content"`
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
	Content   Content   `gorm:"foreignKey:ContentID;references:ID" json:"content"`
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
	FeatureImageURL string   `json:"feature_image_url"`
	IsFeatured      bool     `json:"is_featured"`
	Genres          []Genre  `json:"genres"`
}

type ReplicationLogEntry struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	OpType      string    `gorm:"size:16;not null" json:"op_type"`
	EntityTable string    `gorm:"size:64;not null;column:table_name" json:"table_name"`
	Payload     string    `gorm:"type:text;not null" json:"payload"`
	CreatedAt   time.Time `json:"created_at"`
}

func (ReplicationLogEntry) TableName() string {
	return "replication_log"
}

type ClusterState struct {
	ID               uint  `gorm:"primaryKey" json:"id"`
	LastAppliedLogID int64 `gorm:"column:last_applied_log_id;default:0" json:"last_applied_log_id"`
}

func (ClusterState) TableName() string {
	return "cluster_state"
}

func (u *User) Create() error {
	return DB.Create(u).Error
}

func (p *Profile) Create() error {
	return DB.Create(p).Error
}

func (c *Content) Create() error {
	return DB.Create(c).Error
}

func (g *Genre) Create() error {
	return DB.Create(g).Error
}

func (f *Favorite) Create() error {
	return DB.Create(f).Error
}

func (w *WatchHistory) Create() error {
	return DB.Create(w).Error
}

func (cg *ContentGenre) Create() error {
	return DB.Create(cg).Error
}
