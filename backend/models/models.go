package models

import "time"

type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	APIKey       string    `json:"api_key"`
	CreatedAt    time.Time `json:"created_at"`
}

type Link struct {
	ID                 int        `json:"id"`
	UserID             int        `json:"user_id"`
	OriginalURL        string     `json:"original_url"`
	ShortCode          string     `json:"short_code"`
	CustomAlias        *string    `json:"custom_alias,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	ExpiresAt          *time.Time `json:"expires_at,omitempty"`
	TotalClicks        int        `json:"total_clicks,omitempty"`
	PreviewTitle       *string    `json:"preview_title,omitempty"`
	PreviewDescription *string    `json:"preview_description,omitempty"`
	PreviewImageURL    *string    `json:"preview_image_url,omitempty"`
}

type Click struct {
	ID        int       `json:"id"`
	LinkID    int       `json:"link_id"`
	Timestamp time.Time `json:"timestamp"`
	IPAddress string    `json:"ip_address"`
	Country   string    `json:"country"`
	Referrer  string    `json:"referrer"`
	UserAgent string    `json:"user_agent"`
}

type Analytics struct {
	TotalClicks  int              `json:"total_clicks"`
	ClicksToday  int              `json:"clicks_today"`
	CreatedAt    time.Time        `json:"created_at"`
	ExpiresAt    *time.Time       `json:"expires_at,omitempty"`
	TimeSeries   []DayCount       `json:"time_series"`
	TopReferrers []StringCount    `json:"top_referrers"`
	TopCountries []StringCount    `json:"top_countries"`
}

type DayCount struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type StringCount struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}
