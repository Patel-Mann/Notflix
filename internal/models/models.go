package models

type User struct {
	ID               int    `json:"id"`
	Email            string `json:"email"`
	FullName         string `json:"full_name"`
	IsAdmin          bool   `json:"is_admin"`
	SubscriptionType string `json:"subscription_type"`
}

type Content struct {
	ID           int     `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Type         string  `json:"type"`
	ReleaseYear  int     `json:"release_year"`
	Rating       string  `json:"rating"`
	IMDBRating   float64 `json:"imdb_rating"`
	ThumbnailURL string  `json:"thumbnail_url"`
	VideoURL     string  `json:"video_url"`
	TrailerURL   string  `json:"trailer_url"`
	IsFeatured   bool    `json:"is_featured"`
	ViewCount    int     `json:"view_count"`
}

type PageData struct {
	Title   string
	Content []Content
}
