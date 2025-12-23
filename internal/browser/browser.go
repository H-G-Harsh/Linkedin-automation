package browser

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"linkedin-automation-poc/internal/config"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/stealth"
)

// Manager handles browser lifecycle and stealth setup
type Manager struct {
	config      *config.Config
	browser     *rod.Browser
	page        *rod.Page
	fingerprint *stealth.FingerprintMasker
	launcher    *launcher.Launcher
}

// NewManager creates a new browser manager
func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		config: cfg,
		fingerprint: stealth.NewFingerprintMasker(
			cfg.Browser.Viewport.MinWidth,
			cfg.Browser.Viewport.MaxWidth,
			cfg.Browser.Viewport.MinHeight,
			cfg.Browser.Viewport.MaxHeight,
		),
	}
}

// Initialize sets up the browser with stealth configuration
func (m *Manager) Initialize() error {
	logger.Info("Initializing browser...")

	// Create user data directory if it doesn't exist
	if err := os.MkdirAll(m.config.Browser.UserDataDir, 0755); err != nil {
		return fmt.Errorf("failed to create user data directory: %w", err)
	}

	// Setup launcher - try to use system Chrome first
	m.launcher = launcher.New().
		Headless(m.config.Browser.Headless).
		UserDataDir(m.config.Browser.UserDataDir).
		Set("disable-blink-features", "AutomationControlled").
		Set("disable-dev-shm-usage").
		Set("no-sandbox").
		Set("remote-debugging-port", "0"). // Use random available port
		Leakless(false) // Disable leakless to avoid antivirus issues

	// Launch browser
	url, err := m.launcher.Launch()
	if err != nil {
		return fmt.Errorf("failed to launch browser: %w", err)
	}

	// Connect to browser
	m.browser = rod.New().ControlURL(url)
	if err := m.browser.Connect(); err != nil {
		return fmt.Errorf("failed to connect to browser: %w", err)
	}

	logger.Info("Browser initialized successfully")
	return nil
}

// NewPage creates a new page with stealth applied
func (m *Manager) NewPage() (*rod.Page, error) {
	if m.browser == nil {
		return nil, fmt.Errorf("browser not initialized")
	}

	logger.Debug("Creating new page")

	page, err := m.browser.Page(proto.TargetCreateTarget{})
	if err != nil {
		return nil, fmt.Errorf("failed to create page: %w", err)
	}

	// Apply stealth techniques
	if err := m.fingerprint.ApplyToPage(page); err != nil {
		page.Close()
		return nil, fmt.Errorf("failed to apply stealth: %w", err)
	}

	m.page = page
	logger.Debug("New page created with stealth applied")

	return page, nil
}

// GetPage returns the current page
func (m *Manager) GetPage() *rod.Page {
	return m.page
}

// GetBrowser returns the browser instance
func (m *Manager) GetBrowser() *rod.Browser {
	return m.browser
}

// GetFingerprint returns the fingerprint masker
func (m *Manager) GetFingerprint() *stealth.FingerprintMasker {
	return m.fingerprint
}

// SaveCookies saves browser cookies to disk
func (m *Manager) SaveCookies() error {
	if m.page == nil {
		return fmt.Errorf("no active page")
	}

	logger.Debug("Saving cookies")

	cookies, err := m.page.Cookies([]string{})
	if err != nil {
		return fmt.Errorf("failed to get cookies: %w", err)
	}

	// Create cookie directory
	cookieDir := filepath.Dir(m.config.Storage.CookiePath)
	if err := os.MkdirAll(cookieDir, 0755); err != nil {
		return fmt.Errorf("failed to create cookie directory: %w", err)
	}

	// Convert cookies to cookie params for setting
	// Note: In a real implementation, you'd serialize cookies to JSON file
	// For now, just log the count
	logger.Infof("Would save %d cookies to %s", len(cookies), m.config.Storage.CookiePath)
	return nil
}

// LoadCookies loads cookies from disk
func (m *Manager) LoadCookies() error {
	if m.page == nil {
		return fmt.Errorf("no active page")
	}

	logger.Debug("Loading cookies")

	// Check if cookie file exists
	if _, err := os.Stat(m.config.Storage.CookiePath); os.IsNotExist(err) {
		logger.Info("No saved cookies found")
		return nil
	}

	// Load cookies
	// Note: Rod doesn't have a direct load from file, so we'd need to implement
	// JSON serialization. For now, this is a placeholder.
	logger.Info("Cookie loading would be implemented here")

	return nil
}

// Close closes the browser and cleans up resources
func (m *Manager) Close() error {
	logger.Info("Closing browser")

	if m.page != nil {
		if err := m.page.Close(); err != nil {
			logger.Warnf("Failed to close page: %v", err)
		}
	}

	if m.browser != nil {
		if err := m.browser.Close(); err != nil {
			return fmt.Errorf("failed to close browser: %w", err)
		}
	}

	if m.launcher != nil {
		m.launcher.Cleanup()
	}

	logger.Info("Browser closed successfully")
	return nil
}

// Navigate navigates to a URL with error handling
func (m *Manager) Navigate(url string) error {
	if m.page == nil {
		return fmt.Errorf("no active page")
	}

	logger.Infof("Navigating to: %s", url)

	if err := m.page.Navigate(url); err != nil {
		return fmt.Errorf("failed to navigate: %w", err)
	}

	if err := m.page.WaitLoad(); err != nil {
		return fmt.Errorf("failed to wait for page load: %w", err)
	}

	logger.Debug("Navigation completed")
	return nil
}

// WaitForNavigation waits for navigation to complete
func (m *Manager) WaitForNavigation() error {
	if m.page == nil {
		return fmt.Errorf("no active page")
	}

	return m.page.WaitLoad()
}

// Screenshot takes a screenshot of the current page
func (m *Manager) Screenshot(path string) error {
	if m.page == nil {
		return fmt.Errorf("no active page")
	}

	logger.Debugf("Taking screenshot: %s", path)

	data, err := m.page.Screenshot(false, nil)
	if err != nil {
		return fmt.Errorf("failed to take screenshot: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to save screenshot: %w", err)
	}

	logger.Infof("Screenshot saved to: %s", path)
	return nil
}
