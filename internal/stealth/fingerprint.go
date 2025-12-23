package stealth

import (
	"fmt"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/stealth"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/utils"
)

// FingerprintMasker handles browser fingerprint masking
type FingerprintMasker struct {
	userAgent string
	viewport  Viewport
}

// Viewport represents browser viewport dimensions
type Viewport struct {
	Width  int
	Height int
}

// NewFingerprintMasker creates a new fingerprint masker
func NewFingerprintMasker(minWidth, maxWidth, minHeight, maxHeight int) *FingerprintMasker {
	return &FingerprintMasker{
		userAgent: generateUserAgent(),
		viewport: Viewport{
			Width:  utils.RandomInt(minWidth, maxWidth),
			Height: utils.RandomInt(minHeight, maxHeight),
		},
	}
}

// Apply applies stealth techniques to the browser
func (f *FingerprintMasker) Apply(browser *rod.Browser) error {
	logger.Info("Applying browser fingerprint masking")

	// Apply stealth plugin (removes navigator.webdriver, etc.)
	// This is done at page level in ApplyToPage

	logger.Infof("User Agent: %s", f.userAgent)
	logger.Infof("Viewport: %dx%d", f.viewport.Width, f.viewport.Height)

	return nil
}

// ApplyToPage applies stealth techniques to a specific page
func (f *FingerprintMasker) ApplyToPage(page *rod.Page) error {
	// Inject stealth scripts directly
	_, err := page.Eval(stealth.JS)
	if err != nil {
		logger.Warnf("Failed to inject stealth scripts: %v", err)
	}

	// Set viewport
	if err := page.SetViewport(&proto.EmulationSetDeviceMetricsOverride{
		Width:  f.viewport.Width,
		Height: f.viewport.Height,
	}); err != nil {
		return fmt.Errorf("failed to set viewport: %w", err)
	}

	// Set user agent
	if err := page.SetUserAgent(&proto.NetworkSetUserAgentOverride{
		UserAgent: f.userAgent,
	}); err != nil {
		return fmt.Errorf("failed to set user agent: %w", err)
	}

	// Additional fingerprint masking via JavaScript
	if err := f.injectFingerprintScripts(page); err != nil {
		return fmt.Errorf("failed to inject fingerprint scripts: %w", err)
	}

	logger.Debug("Stealth techniques applied to page")
	return nil
}

// injectFingerprintScripts injects JavaScript to mask additional fingerprints
func (f *FingerprintMasker) injectFingerprintScripts(page *rod.Page) error {
	scripts := []string{
		// Mask webdriver property
		`Object.defineProperty(navigator, 'webdriver', {get: () => undefined})`,

		// Mask plugins
		`Object.defineProperty(navigator, 'plugins', {get: () => [1, 2, 3, 4, 5]})`,

		// Mask languages
		`Object.defineProperty(navigator, 'languages', {get: () => ['en-US', 'en']})`,

		// Mask chrome property
		`window.chrome = {runtime: {}}`,

		// Mask permissions
		`const originalQuery = window.navigator.permissions.query;
		window.navigator.permissions.query = (parameters) => (
			parameters.name === 'notifications' ?
				Promise.resolve({state: Notification.permission}) :
				originalQuery(parameters)
		)`,
	}

	for _, script := range scripts {
		if _, err := page.Eval(script); err != nil {
			logger.Warnf("Failed to inject fingerprint script: %v", err)
			// Continue with other scripts even if one fails
		}
	}

	return nil
}

// GetViewport returns the current viewport
func (f *FingerprintMasker) GetViewport() Viewport {
	return f.viewport
}

// GetUserAgent returns the current user agent
func (f *FingerprintMasker) GetUserAgent() string {
	return f.userAgent
}

// generateUserAgent generates a realistic user agent string
func generateUserAgent() string {
	// Common Chrome versions
	chromeVersions := []string{
		"120.0.0.0",
		"119.0.0.0",
		"118.0.0.0",
		"117.0.0.0",
	}

	// Operating systems
	platforms := []struct {
		os      string
		version string
	}{
		{"Windows NT 10.0; Win64; x64", "Windows 10"},
		{"Macintosh; Intel Mac OS X 10_15_7", "macOS"},
		{"X11; Linux x86_64", "Linux"},
	}

	chromeVersion := utils.RandomChoice(chromeVersions)
	platform := utils.RandomChoice(platforms)

	return fmt.Sprintf(
		"Mozilla/5.0 (%s) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%s Safari/537.36",
		platform.os,
		chromeVersion,
	)
}

// RandomizeViewport generates a new random viewport
func (f *FingerprintMasker) RandomizeViewport(minWidth, maxWidth, minHeight, maxHeight int) {
	f.viewport = Viewport{
		Width:  utils.RandomInt(minWidth, maxWidth),
		Height: utils.RandomInt(minHeight, maxHeight),
	}
	logger.Infof("Viewport randomized to: %dx%d", f.viewport.Width, f.viewport.Height)
}
