package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/models"
)

// Storage handles database operations
type Storage struct {
	db *sql.DB
}

// New creates a new storage instance
func New(dbPath string) (*Storage, error) {
	logger.Infof("Opening database: %s", dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	storage := &Storage{db: db}

	// Initialize schema
	if err := storage.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	logger.Info("Database initialized successfully")
	return storage, nil
}

// initSchema creates database tables
func (s *Storage) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_url TEXT UNIQUE NOT NULL,
		name TEXT,
		title TEXT,
		company TEXT,
		location TEXT,
		connected BOOLEAN DEFAULT 0,
		message_sent BOOLEAN DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS connection_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_id INTEGER NOT NULL,
		profile_url TEXT NOT NULL,
		note TEXT,
		status TEXT DEFAULT 'pending',
		sent_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (profile_id) REFERENCES profiles(id)
	);

	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_id INTEGER NOT NULL,
		profile_url TEXT NOT NULL,
		content TEXT NOT NULL,
		sent_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (profile_id) REFERENCES profiles(id)
	);

	CREATE TABLE IF NOT EXISTS daily_stats (
		date TEXT PRIMARY KEY,
		connections_sent INTEGER DEFAULT 0,
		messages_sent INTEGER DEFAULT 0,
		profiles_viewed INTEGER DEFAULT 0,
		checkpoints_hit INTEGER DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_profiles_url ON profiles(profile_url);
	CREATE INDEX IF NOT EXISTS idx_connection_requests_status ON connection_requests(status);
	CREATE INDEX IF NOT EXISTS idx_daily_stats_date ON daily_stats(date);
	`

	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	return nil
}

// SaveProfile saves or updates a profile
func (s *Storage) SaveProfile(profile *models.Profile) error {
	query := `
	INSERT INTO profiles (profile_url, name, title, company, location, connected, message_sent)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(profile_url) DO UPDATE SET
		name = excluded.name,
		title = excluded.title,
		company = excluded.company,
		location = excluded.location,
		connected = excluded.connected,
		message_sent = excluded.message_sent,
		updated_at = CURRENT_TIMESTAMP
	`

	result, err := s.db.Exec(query, profile.ProfileURL, profile.Name, profile.Title,
		profile.Company, profile.Location, profile.Connected, profile.MessageSent)
	if err != nil {
		return fmt.Errorf("failed to save profile: %w", err)
	}

	if profile.ID == 0 {
		id, _ := result.LastInsertId()
		profile.ID = id
	}

	return nil
}

// GetProfile retrieves a profile by URL
func (s *Storage) GetProfile(profileURL string) (*models.Profile, error) {
	query := `SELECT id, profile_url, name, title, company, location, connected, message_sent, created_at, updated_at
			  FROM profiles WHERE profile_url = ?`

	var profile models.Profile
	err := s.db.QueryRow(query, profileURL).Scan(
		&profile.ID, &profile.ProfileURL, &profile.Name, &profile.Title,
		&profile.Company, &profile.Location, &profile.Connected, &profile.MessageSent,
		&profile.CreatedAt, &profile.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}

	return &profile, nil
}

// SaveConnectionRequest saves a connection request
func (s *Storage) SaveConnectionRequest(req *models.ConnectionRequest) error {
	query := `INSERT INTO connection_requests (profile_id, profile_url, note, status)
			  VALUES (?, ?, ?, ?)`

	result, err := s.db.Exec(query, req.ProfileID, req.ProfileURL, req.Note, req.Status)
	if err != nil {
		return fmt.Errorf("failed to save connection request: %w", err)
	}

	id, _ := result.LastInsertId()
	req.ID = id

	return nil
}

// SaveMessage saves a sent message
func (s *Storage) SaveMessage(msg *models.Message) error {
	query := `INSERT INTO messages (profile_id, profile_url, content) VALUES (?, ?, ?)`

	result, err := s.db.Exec(query, msg.ProfileID, msg.ProfileURL, msg.Content)
	if err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}

	id, _ := result.LastInsertId()
	msg.ID = id

	return nil
}

// GetDailyStats retrieves stats for a specific date
func (s *Storage) GetDailyStats(date string) (*models.DailyStats, error) {
	query := `SELECT date, connections_sent, messages_sent, profiles_viewed, checkpoints_hit
			  FROM daily_stats WHERE date = ?`

	var stats models.DailyStats
	err := s.db.QueryRow(query, date).Scan(
		&stats.Date, &stats.ConnectionsSent, &stats.MessagesSent,
		&stats.ProfilesViewed, &stats.CheckpointsHit,
	)

	if err == sql.ErrNoRows {
		return &models.DailyStats{Date: date}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get daily stats: %w", err)
	}

	return &stats, nil
}

// UpdateDailyStats updates daily statistics
func (s *Storage) UpdateDailyStats(date string, field string, increment int) error {
	query := fmt.Sprintf(`
	INSERT INTO daily_stats (date, %s) VALUES (?, ?)
	ON CONFLICT(date) DO UPDATE SET %s = %s + ?
	`, field, field, field)

	_, err := s.db.Exec(query, date, increment, increment)
	if err != nil {
		return fmt.Errorf("failed to update daily stats: %w", err)
	}

	return nil
}

// GetTodayStats retrieves today's statistics
func (s *Storage) GetTodayStats() (*models.DailyStats, error) {
	today := time.Now().Format("2006-01-02")
	return s.GetDailyStats(today)
}

// IncrementConnectionsSent increments today's connection count
func (s *Storage) IncrementConnectionsSent() error {
	today := time.Now().Format("2006-01-02")
	return s.UpdateDailyStats(today, "connections_sent", 1)
}

// IncrementMessagesSent increments today's message count
func (s *Storage) IncrementMessagesSent() error {
	today := time.Now().Format("2006-01-02")
	return s.UpdateDailyStats(today, "messages_sent", 1)
}

// IncrementProfilesViewed increments today's profile view count
func (s *Storage) IncrementProfilesViewed() error {
	today := time.Now().Format("2006-01-02")
	return s.UpdateDailyStats(today, "profiles_viewed", 1)
}

// IncrementCheckpointsHit increments today's checkpoint count
func (s *Storage) IncrementCheckpointsHit() error {
	today := time.Now().Format("2006-01-02")
	return s.UpdateDailyStats(today, "checkpoints_hit", 1)
}

// ProfileExists checks if a profile URL already exists
func (s *Storage) ProfileExists(profileURL string) (bool, error) {
	query := `SELECT COUNT(*) FROM profiles WHERE profile_url = ?`

	var count int
	err := s.db.QueryRow(query, profileURL).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check profile existence: %w", err)
	}

	return count > 0, nil
}

// Close closes the database connection
func (s *Storage) Close() error {
	logger.Info("Closing database connection")
	return s.db.Close()
}
