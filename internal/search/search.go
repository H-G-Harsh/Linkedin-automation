package search

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"linkedin-automation-poc/internal/browser"
	"linkedin-automation-poc/internal/config"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/models"
	"linkedin-automation-poc/internal/stealth"
	"linkedin-automation-poc/internal/storage"
	"linkedin-automation-poc/internal/utils"
)

// Searcher handles profile searching
type Searcher struct {
	config  *config.Config
	browser *browser.Manager
	storage *storage.Storage
	timing  *stealth.TimingController
	scroller *stealth.Scroller
}

// New creates a new searcher
func New(cfg *config.Config, browserMgr *browser.Manager, store *storage.Storage) *Searcher {
	page := browserMgr.GetPage()
	return &Searcher{
		config:  cfg,
		browser: browserMgr,
		storage: store,
		timing: stealth.NewTimingController(
			cfg.RateLimits.MinActionDelayMs,
			cfg.RateLimits.MaxActionDelayMs,
		),
		scroller: stealth.NewScroller(page),
	}
}

// Search performs a profile search and returns profile URLs
func (s *Searcher) Search(params models.SearchParams) ([]string, error) {
	logger.Info("Starting profile search")

	var allProfiles []string
	seen := make(map[string]bool)

	// Build search URL
	searchURL := s.buildSearchURL(params)
	logger.Infof("Search URL: %s", searchURL)

	// Navigate to search
	if err := s.browser.Navigate(searchURL); err != nil {
		return nil, fmt.Errorf("failed to navigate to search: %w", err)
	}

	s.timing.PageLoadWait()

	// Random scrolling to simulate reading
	if s.config.Stealth.RandomScrolling.Enabled && utils.RandomBool(s.config.Stealth.RandomScrolling.Probability) {
		s.scroller.ReadingScroll()
	}

	page := s.browser.GetPage()

	// Extract profiles from current page
	profiles, err := s.extractProfilesFromPage(page)
	if err != nil {
		return nil, fmt.Errorf("failed to extract profiles: %w", err)
	}

	// Deduplicate and add to results
	for _, profileURL := range profiles {
		if !seen[profileURL] {
			seen[profileURL] = true
			allProfiles = append(allProfiles, profileURL)

			// Save to database
			if err := s.saveProfile(profileURL); err != nil {
				logger.Warnf("Failed to save profile: %v", err)
			}

			// Increment stats
			s.storage.IncrementProfilesViewed()
		}

		// Check if we've reached max results
		if len(allProfiles) >= params.MaxResults {
			break
		}
	}

	// Handle pagination if needed
	if len(allProfiles) < params.MaxResults {
		s.handlePagination(page, &allProfiles, seen, params.MaxResults)
	}

	logger.Infof("Search completed: found %d unique profiles", len(allProfiles))
	return allProfiles, nil
}

// buildSearchURL constructs a LinkedIn search URL
func (s *Searcher) buildSearchURL(params models.SearchParams) string {
	baseURL := "https://www.linkedin.com/search/results/people/?"

	queryParams := url.Values{}

	// Build keywords query
	var keywords []string
	keywords = append(keywords, params.JobTitles...)
	keywords = append(keywords, params.Keywords...)

	if len(keywords) > 0 {
		queryParams.Add("keywords", strings.Join(keywords, " "))
	}

	// Add location
	if len(params.Locations) > 0 {
		queryParams.Add("geoUrn", params.Locations[0])
	}

	// Add company (simplified - real implementation would need company URNs)
	if len(params.Companies) > 0 {
		queryParams.Add("company", params.Companies[0])
	}

	return baseURL + queryParams.Encode()
}

// extractProfilesFromPage extracts profile URLs from search results
func (s *Searcher) extractProfilesFromPage(page *rod.Page) ([]string, error) {
	logger.Debug("Extracting profiles from page")

	var profiles []string

	// Find all profile links
	// LinkedIn search results typically have links with /in/ in the URL
	elements, err := page.Elements("a[href*='/in/']")
	if err != nil {
		return nil, fmt.Errorf("failed to find profile links: %w", err)
	}

	for _, element := range elements {
		href, err := element.Attribute("href")
		if err != nil || href == nil {
			continue
		}

		profileURL := *href

		// Clean up URL (remove query parameters)
		if idx := strings.Index(profileURL, "?"); idx != -1 {
			profileURL = profileURL[:idx]
		}

		// Validate it's a profile URL
		if strings.Contains(profileURL, "/in/") && !strings.Contains(profileURL, "/company/") {
			// Make absolute URL
			if !strings.HasPrefix(profileURL, "http") {
				profileURL = "https://www.linkedin.com" + profileURL
			}

			profiles = append(profiles, profileURL)
		}
	}

	logger.Debugf("Extracted %d profile URLs", len(profiles))
	return profiles, nil
}

// handlePagination handles search result pagination
func (s *Searcher) handlePagination(page *rod.Page, allProfiles *[]string, seen map[string]bool, maxResults int) {
	logger.Debug("Handling pagination")

	maxPages := 5 // Limit pagination to avoid excessive requests

	for pageNum := 2; pageNum <= maxPages && len(*allProfiles) < maxResults; pageNum++ {
		// Look for next button
		nextButton, err := page.Element("button[aria-label='Next']")
		if err != nil {
			logger.Debug("No more pages available")
			break
		}

		// Scroll to next button
		if err := s.scroller.ScrollToElement(nextButton); err != nil {
			logger.Warnf("Failed to scroll to next button: %v", err)
			break
		}

		s.timing.ThinkTime()

		// Click next button
		mouseMover := stealth.NewMouseMover(page,
			s.config.Stealth.MouseMovement.BezierPoints,
			s.config.Stealth.MouseMovement.OvershootProbability,
		)

		if err := mouseMover.Click(nextButton); err != nil {
			logger.Warnf("Failed to click next button: %v", err)
			break
		}

		// Wait for page to load
		time.Sleep(3 * time.Second)
		s.timing.PageLoadWait()

		// Random scrolling
		if s.config.Stealth.RandomScrolling.Enabled && utils.RandomBool(s.config.Stealth.RandomScrolling.Probability) {
			s.scroller.LazyScroll()
		}

		// Extract profiles from new page
		profiles, err := s.extractProfilesFromPage(page)
		if err != nil {
			logger.Warnf("Failed to extract profiles from page %d: %v", pageNum, err)
			continue
		}

		// Add new profiles
		for _, profileURL := range profiles {
			if !seen[profileURL] {
				seen[profileURL] = true
				*allProfiles = append(*allProfiles, profileURL)

				// Save to database
				if err := s.saveProfile(profileURL); err != nil {
					logger.Warnf("Failed to save profile: %v", err)
				}

				s.storage.IncrementProfilesViewed()
			}

			if len(*allProfiles) >= maxResults {
				break
			}
		}

		logger.Infof("Page %d: Total profiles collected: %d", pageNum, len(*allProfiles))

		// Delay between pages
		s.timing.ActionDelay()
	}
}

// saveProfile saves a profile to the database
func (s *Searcher) saveProfile(profileURL string) error {
	// Check if already exists
	exists, err := s.storage.ProfileExists(profileURL)
	if err != nil {
		return err
	}

	if exists {
		logger.Debugf("Profile already exists: %s", profileURL)
		return nil
	}

	// Create profile record
	profile := &models.Profile{
		ProfileURL: profileURL,
		Connected:  false,
		MessageSent: false,
	}

	return s.storage.SaveProfile(profile)
}

// SearchByJobTitle searches for profiles by job title
func (s *Searcher) SearchByJobTitle(jobTitle string, maxResults int) ([]string, error) {
	params := models.SearchParams{
		JobTitles:  []string{jobTitle},
		MaxResults: maxResults,
	}
	return s.Search(params)
}

// SearchByCompany searches for profiles by company
func (s *Searcher) SearchByCompany(company string, maxResults int) ([]string, error) {
	params := models.SearchParams{
		Companies:  []string{company},
		MaxResults: maxResults,
	}
	return s.Search(params)
}
