package messaging

import (
	"bytes"
	"fmt"
	"text/template"
	"time"

	"github.com/go-rod/rod"
	"linkedin-automation-poc/internal/browser"
	"linkedin-automation-poc/internal/config"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/models"
	"linkedin-automation-poc/internal/scheduler"
	"linkedin-automation-poc/internal/stealth"
	"linkedin-automation-poc/internal/storage"
	"linkedin-automation-poc/internal/utils"
)

// Messenger handles follow-up messaging
type Messenger struct {
	config    *config.Config
	browser   *browser.Manager
	storage   *storage.Storage
	scheduler *scheduler.Scheduler
	timing    *stealth.TimingController
	scroller  *stealth.Scroller
}

// New creates a new messenger
func New(cfg *config.Config, browserMgr *browser.Manager, store *storage.Storage, sched *scheduler.Scheduler) *Messenger {
	page := browserMgr.GetPage()
	return &Messenger{
		config:    cfg,
		browser:   browserMgr,
		storage:   store,
		scheduler: sched,
		timing: stealth.NewTimingController(
			cfg.RateLimits.MinActionDelayMs,
			cfg.RateLimits.MaxActionDelayMs,
		),
		scroller: stealth.NewScroller(page),
	}
}

// SendMessage sends a message to a profile
func (m *Messenger) SendMessage(profileURL string) error {
	logger.Infof("Sending message to: %s", profileURL)

	// Check if we can send message
	canSend, reason, err := m.scheduler.CanSendMessage()
	if err != nil {
		return fmt.Errorf("failed to check rate limits: %w", err)
	}
	if !canSend {
		return fmt.Errorf("cannot send message: %s", reason)
	}

	// Get profile info
	profile, err := m.storage.GetProfile(profileURL)
	if err != nil {
		return fmt.Errorf("failed to get profile: %w", err)
	}
	if profile == nil {
		return fmt.Errorf("profile not found in database")
	}

	// Check if message already sent
	if profile.MessageSent {
		logger.Infof("Message already sent to: %s", profileURL)
		return nil
	}

	// Navigate to profile
	if err := m.browser.Navigate(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	m.timing.PageLoadWait()

	page := m.browser.GetPage()

	// Find Message button
	messageButton, err := m.findMessageButton(page)
	if err != nil {
		return fmt.Errorf("failed to find message button: %w", err)
	}

	// Scroll to button
	if err := m.scroller.ScrollToElement(messageButton); err != nil {
		return fmt.Errorf("failed to scroll to message button: %w", err)
	}

	m.timing.ThinkTime()

	// Click message button
	mouseMover := stealth.NewMouseMover(page,
		m.config.Stealth.MouseMovement.BezierPoints,
		m.config.Stealth.MouseMovement.OvershootProbability,
	)

	if err := mouseMover.Click(messageButton); err != nil {
		return fmt.Errorf("failed to click message button: %w", err)
	}

	// Wait for message box to appear
	time.Sleep(2 * time.Second)

	// Find message input
	messageInput, err := m.findMessageInput(page)
	if err != nil {
		return fmt.Errorf("failed to find message input: %w", err)
	}

	// Generate message
	profileData := &models.TemplateData{
		FirstName: profile.Name,
		FullName:  profile.Name,
		Company:   profile.Company,
		Title:     profile.Title,
	}

	message, err := m.generateMessage(profileData)
	if err != nil {
		return fmt.Errorf("failed to generate message: %w", err)
	}

	// Type message
	typer := stealth.NewTyper(page,
		m.config.RateLimits.TypingDelayMsMin,
		m.config.RateLimits.TypingDelayMsMax,
		m.config.Stealth.TypingSimulation.TypoProbability,
	)

	if err := typer.TypeIntoElement(messageInput, message); err != nil {
		return fmt.Errorf("failed to type message: %w", err)
	}

	m.timing.ShortPause()

	// Find and click Send button
	if err := m.clickSendButton(page, mouseMover); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	// Save message to database
	if err := m.saveMessage(profile.ID, profileURL, message); err != nil {
		logger.Warnf("Failed to save message: %v", err)
	}

	// Update profile
	profile.MessageSent = true
	if err := m.storage.SaveProfile(profile); err != nil {
		logger.Warnf("Failed to update profile: %v", err)
	}

	// Update stats
	m.storage.IncrementMessagesSent()

	logger.Infof("Message sent successfully to: %s", profileURL)
	m.timing.ActionDelay()

	return nil
}

// findMessageButton finds the Message button on a profile
func (m *Messenger) findMessageButton(page *rod.Page) (*rod.Element, error) {
	selectors := []string{
		"button[aria-label*='Message']",
		"button:has-text('Message')",
		"a[href*='/messaging/thread/']",
	}

	for _, selector := range selectors {
		element, err := page.Element(selector)
		if err == nil {
			logger.Debug("Found Message button")
			return element, nil
		}
	}

	return nil, fmt.Errorf("message button not found")
}

// findMessageInput finds the message input field
func (m *Messenger) findMessageInput(page *rod.Page) (*rod.Element, error) {
	selectors := []string{
		"div[role='textbox'][contenteditable='true']",
		"textarea[name='message']",
		"div.msg-form__contenteditable",
	}

	for _, selector := range selectors {
		element, err := page.Element(selector)
		if err == nil {
			logger.Debug("Found message input")
			return element, nil
		}
	}

	return nil, fmt.Errorf("message input not found")
}

// clickSendButton finds and clicks the Send button
func (m *Messenger) clickSendButton(page *rod.Page, mouseMover *stealth.MouseMover) error {
	selectors := []string{
		"button[type='submit'][aria-label*='Send']",
		"button:has-text('Send')",
		"button.msg-form__send-button",
	}

	var sendButton *rod.Element
	var err error

	for _, selector := range selectors {
		sendButton, err = page.Element(selector)
		if err == nil {
			break
		}
	}

	if sendButton == nil {
		return fmt.Errorf("send button not found")
	}

	m.timing.ShortPause()

	if err := mouseMover.Click(sendButton); err != nil {
		return fmt.Errorf("failed to click send button: %w", err)
	}

	// Wait for message to be sent
	time.Sleep(2 * time.Second)

	return nil
}

// generateMessage generates a personalized message
func (m *Messenger) generateMessage(data *models.TemplateData) (string, error) {
	if len(m.config.Messaging.Templates) == 0 {
		return "", fmt.Errorf("no message templates configured")
	}

	// Choose random template
	templateStr := utils.RandomChoice(m.config.Messaging.Templates)

	// Parse and execute template
	tmpl, err := template.New("message").Parse(templateStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// saveMessage saves a sent message to database
func (m *Messenger) saveMessage(profileID int64, profileURL, content string) error {
	message := &models.Message{
		ProfileID:  profileID,
		ProfileURL: profileURL,
		Content:    content,
		SentAt:     time.Now(),
	}

	return m.storage.SaveMessage(message)
}

// SendBulkMessages sends messages to multiple profiles
func (m *Messenger) SendBulkMessages(profileURLs []string) (int, error) {
	logger.Infof("Sending bulk messages to %d profiles", len(profileURLs))

	successCount := 0
	failCount := 0

	for i, profileURL := range profileURLs {
		// Check if we can still send messages
		canSend, reason, err := m.scheduler.CanSendMessage()
		if err != nil {
			return successCount, fmt.Errorf("failed to check rate limits: %w", err)
		}
		if !canSend {
			logger.Warnf("Stopping bulk send: %s", reason)
			break
		}

		// Send message
		if err := m.SendMessage(profileURL); err != nil {
			logger.Errorf("Failed to send message to %s: %v", profileURL, err)
			failCount++
			continue
		}

		successCount++
		logger.Infof("Progress: %d/%d (success: %d, failed: %d)", i+1, len(profileURLs), successCount, failCount)

		// Take cooldown after every N messages
		if m.scheduler.ShouldTakeCooldown(successCount, 5) {
			logger.Info("Taking cooldown break")
			m.timing.BurstDelay()
		}
	}

	logger.Infof("Bulk send completed: %d successful, %d failed", successCount, failCount)
	return successCount, nil
}

// GetPendingFollowUps returns profiles that need follow-up messages
// This is a mock implementation - real version would check connection acceptance
func (m *Messenger) GetPendingFollowUps() ([]string, error) {
	logger.Info("Getting pending follow-ups (mock implementation)")

	// In a real implementation, this would:
	// 1. Query database for accepted connections
	// 2. Filter by delay period (e.g., 2 days after acceptance)
	// 3. Exclude profiles that already received messages
	// 4. Return list of profile URLs

	// For now, return empty list
	return []string{}, nil
}
