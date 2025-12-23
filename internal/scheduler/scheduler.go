package scheduler

import (
	"fmt"
	"time"

	"linkedin-automation-poc/internal/config"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/models"
	"linkedin-automation-poc/internal/storage"
)

// Scheduler manages rate limiting and business hours
type Scheduler struct {
	config  *config.Config
	storage *storage.Storage
}

// New creates a new scheduler
func New(cfg *config.Config, store *storage.Storage) *Scheduler {
	return &Scheduler{
		config:  cfg,
		storage: store,
	}
}

// CanSendConnection checks if we can send a connection request
func (s *Scheduler) CanSendConnection() (bool, string, error) {
	// Check business hours
	if !s.IsWithinBusinessHours() {
		return false, "outside business hours", nil
	}

	// Check daily limit
	stats, err := s.storage.GetTodayStats()
	if err != nil {
		return false, "", fmt.Errorf("failed to get stats: %w", err)
	}

	if stats.ConnectionsSent >= s.config.RateLimits.MaxConnectionsPerDay {
		return false, fmt.Sprintf("daily limit reached (%d/%d)",
			stats.ConnectionsSent, s.config.RateLimits.MaxConnectionsPerDay), nil
	}

	return true, "", nil
}

// CanSendMessage checks if we can send a message
func (s *Scheduler) CanSendMessage() (bool, string, error) {
	// Check business hours
	if !s.IsWithinBusinessHours() {
		return false, "outside business hours", nil
	}

	// Check daily limit
	stats, err := s.storage.GetTodayStats()
	if err != nil {
		return false, "", fmt.Errorf("failed to get stats: %w", err)
	}

	if stats.MessagesSent >= s.config.RateLimits.MaxMessagesPerDay {
		return false, fmt.Sprintf("daily limit reached (%d/%d)",
			stats.MessagesSent, s.config.RateLimits.MaxMessagesPerDay), nil
	}

	return true, "", nil
}

// IsWithinBusinessHours checks if current time is within business hours
func (s *Scheduler) IsWithinBusinessHours() bool {
	if !s.config.BusinessHours.Enabled {
		return true
	}

	// Load timezone
	loc, err := time.LoadLocation(s.config.BusinessHours.Timezone)
	if err != nil {
		logger.Warnf("Failed to load timezone %s, using local time", s.config.BusinessHours.Timezone)
		loc = time.Local
	}

	now := time.Now().In(loc)
	currentHour := now.Hour()

	within := currentHour >= s.config.BusinessHours.StartHour &&
		currentHour < s.config.BusinessHours.EndHour

	if !within {
		logger.Debugf("Outside business hours: current=%d, range=%d-%d",
			currentHour, s.config.BusinessHours.StartHour, s.config.BusinessHours.EndHour)
	}

	return within
}

// WaitForBusinessHours waits until business hours start
func (s *Scheduler) WaitForBusinessHours() {
	if !s.config.BusinessHours.Enabled {
		return
	}

	for !s.IsWithinBusinessHours() {
		loc, _ := time.LoadLocation(s.config.BusinessHours.Timezone)
		now := time.Now().In(loc)

		// Calculate time until business hours start
		var nextStart time.Time
		if now.Hour() < s.config.BusinessHours.StartHour {
			// Today
			nextStart = time.Date(now.Year(), now.Month(), now.Day(),
				s.config.BusinessHours.StartHour, 0, 0, 0, loc)
		} else {
			// Tomorrow
			tomorrow := now.AddDate(0, 0, 1)
			nextStart = time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(),
				s.config.BusinessHours.StartHour, 0, 0, 0, loc)
		}

		waitDuration := time.Until(nextStart)
		logger.Infof("Outside business hours. Waiting %v until %v", waitDuration, nextStart)

		time.Sleep(waitDuration)
	}
}

// GetRemainingConnections returns how many connections can still be sent today
func (s *Scheduler) GetRemainingConnections() (int, error) {
	stats, err := s.storage.GetTodayStats()
	if err != nil {
		return 0, err
	}

	remaining := s.config.RateLimits.MaxConnectionsPerDay - stats.ConnectionsSent
	if remaining < 0 {
		remaining = 0
	}

	return remaining, nil
}

// GetRemainingMessages returns how many messages can still be sent today
func (s *Scheduler) GetRemainingMessages() (int, error) {
	stats, err := s.storage.GetTodayStats()
	if err != nil {
		return 0, err
	}

	remaining := s.config.RateLimits.MaxMessagesPerDay - stats.MessagesSent
	if remaining < 0 {
		remaining = 0
	}

	return remaining, nil
}

// GetTodayStats returns today's statistics
func (s *Scheduler) GetTodayStats() (*models.DailyStats, error) {
	return s.storage.GetTodayStats()
}

// ShouldTakeCooldown determines if a cooldown period is needed
func (s *Scheduler) ShouldTakeCooldown(actionCount int, threshold int) bool {
	return actionCount > 0 && actionCount%threshold == 0
}

// LogStats logs current daily statistics
func (s *Scheduler) LogStats() error {
	stats, err := s.storage.GetTodayStats()
	if err != nil {
		return err
	}

	logger.WithFields(map[string]interface{}{
		"date":             stats.Date,
		"connections_sent": stats.ConnectionsSent,
		"messages_sent":    stats.MessagesSent,
		"profiles_viewed":  stats.ProfilesViewed,
		"checkpoints_hit":  stats.CheckpointsHit,
	}).Info("Daily statistics")

	return nil
}

// IsWeekend checks if today is weekend
func (s *Scheduler) IsWeekend() bool {
	weekday := time.Now().Weekday()
	return weekday == time.Saturday || weekday == time.Sunday
}

// GetNextBusinessDay returns the next business day
func (s *Scheduler) GetNextBusinessDay() time.Time {
	now := time.Now()
	next := now.AddDate(0, 0, 1)

	// Skip weekends
	for next.Weekday() == time.Saturday || next.Weekday() == time.Sunday {
		next = next.AddDate(0, 0, 1)
	}

	return next
}
