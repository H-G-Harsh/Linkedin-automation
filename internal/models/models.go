package models

import "time"

// Profile represents a LinkedIn profile
type Profile struct {
	ID          int64     `json:"id"`
	ProfileURL  string    `json:"profile_url"`
	Name        string    `json:"name"`
	Title       string    `json:"title"`
	Company     string    `json:"company"`
	Location    string    `json:"location"`
	Connected   bool      `json:"connected"`
	MessageSent bool      `json:"message_sent"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ConnectionRequest represents a sent connection request
type ConnectionRequest struct {
	ID         int64     `json:"id"`
	ProfileID  int64     `json:"profile_id"`
	ProfileURL string    `json:"profile_url"`
	Note       string    `json:"note"`
	Status     string    `json:"status"` // pending, accepted, rejected
	SentAt     time.Time `json:"sent_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Message represents a sent message
type Message struct {
	ID         int64     `json:"id"`
	ProfileID  int64     `json:"profile_id"`
	ProfileURL string    `json:"profile_url"`
	Content    string    `json:"content"`
	SentAt     time.Time `json:"sent_at"`
}

// DailyStats tracks daily activity
type DailyStats struct {
	Date              string `json:"date"`
	ConnectionsSent   int    `json:"connections_sent"`
	MessagesSent      int    `json:"messages_sent"`
	ProfilesViewed    int    `json:"profiles_viewed"`
	CheckpointsHit    int    `json:"checkpoints_hit"`
}

// SearchParams defines search criteria
type SearchParams struct {
	JobTitles []string `json:"job_titles"`
	Companies []string `json:"companies"`
	Locations []string `json:"locations"`
	Keywords  []string `json:"keywords"`
	MaxResults int     `json:"max_results"`
}

// TemplateData for message/note templates
type TemplateData struct {
	FirstName string
	LastName  string
	FullName  string
	Company   string
	Title     string
}

// CheckpointType represents different security checkpoints
type CheckpointType string

const (
	CheckpointNone     CheckpointType = "none"
	CheckpointCaptcha  CheckpointType = "captcha"
	Checkpoint2FA      CheckpointType = "2fa"
	CheckpointSecurity CheckpointType = "security"
	CheckpointRateLimit CheckpointType = "rate_limit"
)
