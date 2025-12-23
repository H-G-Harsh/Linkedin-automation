package auth

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"linkedin-automation-poc/internal/browser"
	"linkedin-automation-poc/internal/config"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/models"
	"linkedin-automation-poc/internal/stealth"
	"linkedin-automation-poc/internal/utils"
)

// Authenticator handles LinkedIn authentication
type Authenticator struct {
	config  *config.Config
	browser *browser.Manager
	timing  *stealth.TimingController
}

// New creates a new authenticator
func New(cfg *config.Config, browserMgr *browser.Manager) *Authenticator {
	return &Authenticator{
		config:  cfg,
		browser: browserMgr,
		timing: stealth.NewTimingController(
			cfg.RateLimits.MinActionDelayMs,
			cfg.RateLimits.MaxActionDelayMs,
		),
	}
}

// Login performs LinkedIn login
func (a *Authenticator) Login() (models.CheckpointType, error) {
	logger.Info("Starting LinkedIn login process")

	page := a.browser.GetPage()
	if page == nil {
		return models.CheckpointNone, fmt.Errorf("no active page")
	}

	// Navigate to LinkedIn login page
	if err := a.browser.Navigate("https://www.linkedin.com/login"); err != nil {
		return models.CheckpointNone, fmt.Errorf("failed to navigate to login page: %w", err)
	}

	a.timing.PageLoadWait()

	// Check for checkpoint before login
	if checkpoint := a.DetectCheckpoint(page); checkpoint != models.CheckpointNone {
		return checkpoint, fmt.Errorf("checkpoint detected: %s", checkpoint)
	}

	// Create stealth components
	typer := stealth.NewTyper(page,
		a.config.RateLimits.TypingDelayMsMin,
		a.config.RateLimits.TypingDelayMsMax,
		a.config.Stealth.TypingSimulation.TypoProbability,
	)

	mouseMover := stealth.NewMouseMover(page,
		a.config.Stealth.MouseMovement.BezierPoints,
		a.config.Stealth.MouseMovement.OvershootProbability,
	)

	// Find email input
	emailInput, err := page.Element("#username")
	if err != nil {
		return models.CheckpointNone, fmt.Errorf("failed to find email input: %w", err)
	}

	// Type email with human-like behavior
	logger.Debug("Entering email")
	if err := typer.TypeIntoElement(emailInput, a.config.Credentials.Email); err != nil {
		return models.CheckpointNone, fmt.Errorf("failed to enter email: %w", err)
	}

	a.timing.ShortPause()

	// Find password input
	passwordInput, err := page.Element("#password")
	if err != nil {
		return models.CheckpointNone, fmt.Errorf("failed to find password input: %w", err)
	}

	// Type password
	logger.Debug("Entering password")
	if err := typer.TypeIntoElement(passwordInput, a.config.Credentials.Password); err != nil {
		return models.CheckpointNone, fmt.Errorf("failed to enter password: %w", err)
	}

	a.timing.ThinkTime()

	// Find and click login button
	loginButton, err := page.Element("button[type='submit']")
	if err != nil {
		return models.CheckpointNone, fmt.Errorf("failed to find login button: %w", err)
	}

	logger.Debug("Clicking login button")
	if err := mouseMover.Click(loginButton); err != nil {
		return models.CheckpointNone, fmt.Errorf("failed to click login button: %w", err)
	}

	// Wait for navigation
	logger.Debug("Waiting for login to complete")
	time.Sleep(5 * time.Second)

	// Check for checkpoint after login
	checkpoint := a.DetectCheckpoint(page)
	if checkpoint != models.CheckpointNone {
		logger.Warnf("Checkpoint detected after login: %s", checkpoint)
		return checkpoint, fmt.Errorf("checkpoint detected: %s", checkpoint)
	}

	// Verify login success
	if err := a.VerifyLogin(page); err != nil {
		return models.CheckpointNone, fmt.Errorf("login verification failed: %w", err)
	}

	logger.Info("Login successful")

	// Save cookies for future sessions
	if err := a.browser.SaveCookies(); err != nil {
		logger.Warnf("Failed to save cookies: %v", err)
	}

	return models.CheckpointNone, nil
}

// DetectCheckpoint detects various security checkpoints
func (a *Authenticator) DetectCheckpoint(page *rod.Page) models.CheckpointType {
	url := page.MustInfo().URL

	// Check URL patterns
	if strings.Contains(url, "checkpoint") || strings.Contains(url, "challenge") {
		logger.Warn("Security checkpoint detected in URL")

		// Try to determine specific type
		if strings.Contains(url, "captcha") {
			return models.CheckpointCaptcha
		}
		if strings.Contains(url, "2fa") || strings.Contains(url, "verification") {
			return models.Checkpoint2FA
		}
		return models.CheckpointSecurity
	}

	// Check for CAPTCHA elements
	if has, _, _ := page.Has("iframe[title*='recaptcha']"); has {
		logger.Warn("CAPTCHA detected")
		return models.CheckpointCaptcha
	}

	// Check for 2FA prompts
	if has, _, _ := page.Has("input[id*='verification']"); has {
		logger.Warn("2FA verification detected")
		return models.Checkpoint2FA
	}

	// Check for security verification
	if has, _, _ := page.Has("div[class*='security-verification']"); has {
		logger.Warn("Security verification detected")
		return models.CheckpointSecurity
	}

	// Check for rate limit messages
	bodyText, err := page.Element("body")
	if err == nil {
		text, _ := bodyText.Text()
		if strings.Contains(strings.ToLower(text), "too many requests") ||
			strings.Contains(strings.ToLower(text), "rate limit") {
			logger.Warn("Rate limit detected")
			return models.CheckpointRateLimit
		}
	}

	return models.CheckpointNone
}

// VerifyLogin verifies that login was successful
func (a *Authenticator) VerifyLogin(page *rod.Page) error {
	// Check if we're on the feed page
	url := page.MustInfo().URL

	if strings.Contains(url, "/feed") || strings.Contains(url, "/mynetwork") {
		logger.Debug("Login verified: on feed/network page")
		return nil
	}

	// Check for navigation bar (indicates logged in)
	has, _, _ := page.Has("nav.global-nav")
	if has {
		logger.Debug("Login verified: navigation bar found")
		return nil
	}

	// Check for profile icon
	has, _, _ = page.Has("img[alt*='profile']")
	if has {
		logger.Debug("Login verified: profile icon found")
		return nil
	}

	return fmt.Errorf("login verification failed: not on expected page")
}

// IsLoggedIn checks if already logged in
func (a *Authenticator) IsLoggedIn() bool {
	page := a.browser.GetPage()
	if page == nil {
		return false
	}

	// Try to navigate to feed
	if err := a.browser.Navigate("https://www.linkedin.com/feed"); err != nil {
		return false
	}

	time.Sleep(2 * time.Second)

	// Check if we're actually on the feed
	url := page.MustInfo().URL
	return strings.Contains(url, "/feed")
}

// Logout performs logout
func (a *Authenticator) Logout() error {
	logger.Info("Logging out")

	page := a.browser.GetPage()
	if page == nil {
		return fmt.Errorf("no active page")
	}

	// Navigate to logout URL
	if err := a.browser.Navigate("https://www.linkedin.com/m/logout"); err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}

	time.Sleep(2 * time.Second)
	logger.Info("Logged out successfully")

	return nil
}

// HandleCheckpoint handles detected checkpoints gracefully
func (a *Authenticator) HandleCheckpoint(checkpoint models.CheckpointType) error {
	logger.WithFields(map[string]interface{}{
		"checkpoint": checkpoint,
	}).Error("Security checkpoint detected - exiting gracefully")

	// Take screenshot for debugging
	screenshotPath := fmt.Sprintf("./logs/checkpoint_%s_%d.png",
		checkpoint, time.Now().Unix())

	if err := a.browser.Screenshot(screenshotPath); err != nil {
		logger.Warnf("Failed to take checkpoint screenshot: %v", err)
	} else {
		logger.Infof("Checkpoint screenshot saved: %s", screenshotPath)
	}

	return fmt.Errorf("checkpoint detected: %s - manual intervention required", checkpoint)
}

// RetryLogin attempts login with retry logic
func (a *Authenticator) RetryLogin() (models.CheckpointType, error) {
	retryConfig := utils.DefaultRetryConfig()
	retryConfig.MaxAttempts = 2 // Only retry once for login

	var lastCheckpoint models.CheckpointType

	err := utils.Retry(func() error {
		checkpoint, err := a.Login()
		lastCheckpoint = checkpoint

		if checkpoint != models.CheckpointNone {
			// Don't retry on checkpoints
			return fmt.Errorf("checkpoint detected: %s", checkpoint)
		}

		return err
	}, retryConfig, "login")

	return lastCheckpoint, err
}
