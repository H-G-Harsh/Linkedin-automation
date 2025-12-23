package connect

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"linkedin-automation-poc/internal/browser"
	"linkedin-automation-poc/internal/config"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/models"
	"linkedin-automation-poc/internal/scheduler"
	"linkedin-automation-poc/internal/stealth"
	"linkedin-automation-poc/internal/storage"
	"linkedin-automation-poc/internal/utils"
)

// Connector handles connection requests
type Connector struct {
	config    *config.Config
	browser   *browser.Manager
	storage   *storage.Storage
	scheduler *scheduler.Scheduler
	timing    *stealth.TimingController
	scroller  *stealth.Scroller
}

// New creates a new connector
func New(cfg *config.Config, browserMgr *browser.Manager, store *storage.Storage, sched *scheduler.Scheduler) *Connector {
	page := browserMgr.GetPage()
	return &Connector{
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

// SendConnectionRequest sends a connection request to a profile
func (c *Connector) SendConnectionRequest(profileURL string) error {
	logger.Infof("Sending connection request to: %s", profileURL)

	// Check if we can send connection
	canSend, reason, err := c.scheduler.CanSendConnection()
	if err != nil {
		return fmt.Errorf("failed to check rate limits: %w", err)
	}
	if !canSend {
		return fmt.Errorf("cannot send connection: %s", reason)
	}

	// Navigate to profile
	if err := c.browser.Navigate(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	c.timing.PageLoadWait()

	page := c.browser.GetPage()

	// Random scrolling to simulate reading profile
	if c.config.Stealth.RandomScrolling.Enabled && utils.RandomBool(c.config.Stealth.RandomScrolling.Probability) {
		logger.Info("Simulating profile reading with scrolling...")
		c.scroller.ReadingScroll()
	} else {
		logger.Info("Skipping random scrolling")
		time.Sleep(2 * time.Second) // Brief pause anyway
	}

	// Extract profile info
	logger.Info("Extracting profile information...")
	profileInfo := c.extractProfileInfo(page)
	logger.Infof("Profile info: %s (%s)", profileInfo.FullName, profileInfo.Title)

	// Find Add button (or More button if Add is hidden)
	logger.Info("Looking for Add button...")
	addButton, err := c.findAddButton(page)
	if err != nil {
		logger.Errorf("Add button not found: %v", err)
		return fmt.Errorf("failed to find add button: %w", err)
	}
	logger.Info("✓ Add button found!")

	// Scroll to button
	logger.Info("Scrolling to Add button...")
	if err := c.scroller.ScrollToElement(addButton); err != nil {
		logger.Warnf("Failed to scroll to add button: %v", err)
	} else {
		logger.Info("✓ Scrolled to Add button")
	}

	logger.Info("Thinking before clicking... (1-5 seconds)")
	c.timing.ThinkTime()

	// Click "Add" button
	logger.Info("Attempting to click 'Add' button...")
	
	// Try direct click first
	err = addButton.Click(proto.InputMouseButtonLeft, 1)
	if err != nil {
		logger.Warnf("Direct click failed: %v, trying MustClick...", err)
		addButton.MustClick()
		logger.Info("✓ MustClick executed")
	} else {
		logger.Info("✓ Direct click succeeded")
	}
	
	logger.Info("✓ 'Add' button clicked successfully!")
	
	// Wait for modal to appear
	logger.Info("Waiting for invitation modal to appear...")
	time.Sleep(2 * time.Second)
	
	// Handle the "Add a note" vs "Send without a note" modal
	if c.config.Connection.SendNote {
		logger.Info("Clicking 'Add a note' button...")
		if err := c.clickAddNoteButton(page); err != nil {
			logger.Warnf("Failed to click 'Add a note' button: %v", err)
			logger.Info("Falling back to 'Send without a note'...")
			if err := c.clickSendWithoutNoteButton(page); err != nil {
				return fmt.Errorf("failed to send connection: %w", err)
			}
		} else {
			// Successfully clicked "Add a note", now type the note
			logger.Info("✓ 'Add a note' button clicked")
			time.Sleep(2 * time.Second)
			
			// Type the note
			if err := c.typeConnectionNote(page, profileInfo); err != nil {
				logger.Warnf("Failed to type note: %v", err)
				return fmt.Errorf("failed to type connection note: %w", err)
			}
			
			// Click Send button
			logger.Info("Looking for Send button...")
			if err := c.clickSendButton(page); err != nil {
				return fmt.Errorf("failed to click send button: %w", err)
			}
		}
	} else {
		logger.Info("Clicking 'Send without a note' button...")
		if err := c.clickSendWithoutNoteButton(page); err != nil {
			return fmt.Errorf("failed to send connection: %w", err)
		}
	}
	
	logger.Info("✓ Connection request sent!")

	// Save connection request to database
	if err := c.saveConnectionRequest(profileURL, profileInfo); err != nil {
		logger.Warnf("Failed to save connection request: %v", err)
	}

	// Update stats
	c.storage.IncrementConnectionsSent()

	logger.Infof("Connection request sent successfully to: %s", profileURL)
	c.timing.ActionDelay()

	return nil
}

// findAddButton finds the "Add" button on a profile (or "More" button if Add is hidden)
func (c *Connector) findAddButton(page *rod.Page) (*rod.Element, error) {
	logger.Debug("Searching for Add button...")
	
	// First try to find "Add" button directly
	directSelectors := []string{
		"button.artdeco-button--primary",
		"button.artdeco-button--secondary",
		"button[aria-label*='Add']",
		"button[aria-label*='Invite']",
	}
	
	for i, selector := range directSelectors {
		logger.Debugf("Trying direct selector %d: %s", i+1, selector)
		elements, err := page.Elements(selector)
		if err == nil && len(elements) > 0 {
			for _, element := range elements {
				visible, _ := element.Visible()
				if !visible {
					continue
				}
				
				// Check button text
				text, err := element.Text()
				if err == nil {
					text = strings.TrimSpace(text)
					logger.Debugf("Found button with text: '%s'", text)
					
					// Look for "Add" button (case insensitive)
					if strings.Contains(strings.ToLower(text), "add") {
						logger.Infof("✓ Found 'Add' button with selector: %s", selector)
						return element, nil
					}
				}
				
				// Check aria-label
				ariaLabel, _ := element.Attribute("aria-label")
				if ariaLabel != nil && *ariaLabel != "" {
					logger.Debugf("Found button with aria-label: '%s'", *ariaLabel)
					if strings.Contains(strings.ToLower(*ariaLabel), "add") || 
					   strings.Contains(strings.ToLower(*ariaLabel), "invite") {
						logger.Infof("✓ Found 'Add' button via aria-label: %s", *ariaLabel)
						return element, nil
					}
				}
			}
		}
	}
	
	// If "Add" not found, try to find "More" button
	logger.Info("'Add' button not found directly, looking for 'More' button...")
	moreButton, err := c.findMoreButton(page)
	if err != nil {
		logger.Warn("'More' button also not found, scanning all buttons...")
	} else {
		// Click "More" button to reveal dropdown
		logger.Info("✓ Found 'More' button, clicking to reveal options...")
		err = moreButton.Click(proto.InputMouseButtonLeft, 1)
		if err != nil {
			moreButton.MustClick()
		}
		time.Sleep(2 * time.Second)
		
		// Now try to find "Add" in the dropdown
		logger.Info("Looking for 'Add' option in More dropdown...")
		addInDropdown, err := c.findAddInMoreDropdown(page)
		if err == nil {
			logger.Info("✓ Found 'Add' option in More dropdown")
			return addInDropdown, nil
		}
		logger.Warnf("'Add' not found in More dropdown: %v", err)
	}
	
	// Fallback: Scan ALL buttons on the page and find by text content
	logger.Info("Scanning all buttons on page for 'Add' button...")
	buttons, err := page.Elements("button")
	if err != nil {
		return nil, fmt.Errorf("failed to get buttons: %w", err)
	}
	
	logger.Infof("Found %d total buttons on page, scanning for 'Add' button...", len(buttons))
	
	for i, btn := range buttons {
		// Check if button is visible
		visible, _ := btn.Visible()
		if !visible {
			continue
		}
		
		// Get button text
		text, err := btn.Text()
		if err != nil {
			continue
		}
		text = strings.TrimSpace(text)
		
		// Get aria-label
		ariaLabel, _ := btn.Attribute("aria-label")
		ariaLabelStr := ""
		if ariaLabel != nil {
			ariaLabelStr = *ariaLabel
		}
		
		// Log first 10 visible buttons for debugging
		if i < 10 {
			logger.Debugf("Button %d: text='%s', aria-label='%s'", i+1, text, ariaLabelStr)
		}
		
		// Check for "Add" button (case insensitive)
		textLower := strings.ToLower(text)
		ariaLower := strings.ToLower(ariaLabelStr)
		
		if textLower == "add" || 
		   strings.Contains(ariaLower, "add") ||
		   strings.Contains(ariaLower, "invite") {
			logger.Infof("✓ Found 'Add' button at index %d: text='%s', aria-label='%s'", i+1, text, ariaLabelStr)
			return btn, nil
		}
	}
	
	logger.Error("❌ 'Add' button not found - profile may already be connected or pending")
	return nil, fmt.Errorf("add button not found - profile may already be connected or pending")
}

// findMoreButton finds the "More" button on a profile
func (c *Connector) findMoreButton(page *rod.Page) (*rod.Element, error) {
	logger.Debug("Searching for 'More' button...")
	
	buttons, err := page.Elements("button")
	if err != nil {
		return nil, fmt.Errorf("failed to get buttons: %w", err)
	}
	
	for _, btn := range buttons {
		visible, _ := btn.Visible()
		if !visible {
			continue
		}
		
		text, err := btn.Text()
		if err != nil {
			continue
		}
		text = strings.TrimSpace(text)
		
		ariaLabel, _ := btn.Attribute("aria-label")
		ariaLabelStr := ""
		if ariaLabel != nil {
			ariaLabelStr = *ariaLabel
		}
		
		textLower := strings.ToLower(text)
		ariaLower := strings.ToLower(ariaLabelStr)
		
		if textLower == "more" || strings.Contains(ariaLower, "more") {
			logger.Infof("✓ Found 'More' button: text='%s', aria-label='%s'", text, ariaLabelStr)
			return btn, nil
		}
	}
	
	return nil, fmt.Errorf("more button not found")
}

// findAddInMoreDropdown finds "Add" option in the More dropdown menu
func (c *Connector) findAddInMoreDropdown(page *rod.Page) (*rod.Element, error) {
	logger.Debug("Searching for 'Add' in More dropdown...")
	
	dropdownSelectors := []string{
		"div[role='menu'] button",
		"ul[role='menu'] li",
		"div.artdeco-dropdown__content button",
		"div.artdeco-dropdown__content a",
		"div[role='menu'] div[role='menuitem']",
	}
	
	for _, selector := range dropdownSelectors {
		elements, err := page.Elements(selector)
		if err != nil || len(elements) == 0 {
			continue
		}
		
		logger.Debugf("Found %d dropdown items with selector: %s", len(elements), selector)
		
		for i, element := range elements {
			visible, _ := element.Visible()
			if !visible {
				continue
			}
			
			text, err := element.Text()
			if err != nil {
				continue
			}
			text = strings.TrimSpace(text)
			
			ariaLabel, _ := element.Attribute("aria-label")
			ariaLabelStr := ""
			if ariaLabel != nil {
				ariaLabelStr = *ariaLabel
			}
			
			logger.Debugf("Dropdown item %d: text='%s', aria-label='%s'", i+1, text, ariaLabelStr)
			
			textLower := strings.ToLower(text)
			ariaLower := strings.ToLower(ariaLabelStr)
			
			if strings.Contains(textLower, "add") || 
			   strings.Contains(textLower, "connect") ||
			   strings.Contains(ariaLower, "add") ||
			   strings.Contains(ariaLower, "invite") {
				logger.Infof("✓ Found 'Add' option: text='%s', aria-label='%s'", text, ariaLabelStr)
				return element, nil
			}
		}
	}
	
	return nil, fmt.Errorf("add option not found in more dropdown")
}

// clickAddNoteButton clicks the "Add a note" button in the invitation modal
func (c *Connector) clickAddNoteButton(page *rod.Page) error {
	logger.Debug("Looking for 'Add a note' button in modal...")
	
	buttons, err := page.Elements("button")
	if err != nil {
		return fmt.Errorf("failed to get buttons: %w", err)
	}
	
	for _, btn := range buttons {
		visible, _ := btn.Visible()
		if !visible {
			continue
		}
		
		text, err := btn.Text()
		if err != nil {
			continue
		}
		text = strings.TrimSpace(text)
		
		ariaLabel, _ := btn.Attribute("aria-label")
		ariaLabelStr := ""
		if ariaLabel != nil {
			ariaLabelStr = *ariaLabel
		}
		
		textLower := strings.ToLower(text)
		ariaLower := strings.ToLower(ariaLabelStr)
		
		if strings.Contains(textLower, "add a note") || strings.Contains(ariaLower, "add a note") {
			logger.Infof("✓ Found 'Add a note' button: text='%s'", text)
			err = btn.Click(proto.InputMouseButtonLeft, 1)
			if err != nil {
				btn.MustClick()
			}
			return nil
		}
	}
	
	return fmt.Errorf("add a note button not found")
}

// clickSendWithoutNoteButton clicks the "Send without a note" button in the invitation modal
func (c *Connector) clickSendWithoutNoteButton(page *rod.Page) error {
	logger.Debug("Looking for 'Send without a note' button in modal...")
	
	buttons, err := page.Elements("button")
	if err != nil {
		return fmt.Errorf("failed to get buttons: %w", err)
	}
	
	for _, btn := range buttons {
		visible, _ := btn.Visible()
		if !visible {
			continue
		}
		
		text, err := btn.Text()
		if err != nil {
			continue
		}
		text = strings.TrimSpace(text)
		
		ariaLabel, _ := btn.Attribute("aria-label")
		ariaLabelStr := ""
		if ariaLabel != nil {
			ariaLabelStr = *ariaLabel
		}
		
		textLower := strings.ToLower(text)
		ariaLower := strings.ToLower(ariaLabelStr)
		
		if strings.Contains(textLower, "send without") || 
		   strings.Contains(ariaLower, "send without") ||
		   (strings.Contains(textLower, "send") && strings.Contains(textLower, "note")) {
			logger.Infof("✓ Found 'Send without a note' button: text='%s'", text)
			c.timing.ShortPause()
			err = btn.Click(proto.InputMouseButtonLeft, 1)
			if err != nil {
				btn.MustClick()
			}
			logger.Info("✓ Connection sent without note")
			time.Sleep(2 * time.Second)
			return nil
		}
	}
	
	return fmt.Errorf("send without a note button not found")
}

// typeConnectionNote types a personalized connection note in the textarea
func (c *Connector) typeConnectionNote(page *rod.Page, profileInfo *models.TemplateData) error {
	logger.Info("Looking for note textarea...")
	
	// Try multiple selectors for the textarea
	textareaSelectors := []string{
		"textarea[name='message']",
		"textarea[id*='custom-message']",
		"textarea.msg-form__textarea",
		"textarea",
	}
	
	var noteTextarea *rod.Element
	var err error
	
	for _, selector := range textareaSelectors {
		noteTextarea, err = page.Timeout(time.Second * 3).Element(selector)
		if err == nil {
			logger.Infof("✓ Found note textarea with selector: %s", selector)
			break
		}
	}
	
	if err != nil {
		return fmt.Errorf("note textarea not found: %w", err)
	}
	
	// Generate personalized note
	note, err := c.generateNote(profileInfo)
	if err != nil {
		return fmt.Errorf("failed to generate note: %w", err)
	}
	logger.Infof("Generated note: %s", note)
	
	// Type note with human-like behavior
	logger.Info("Typing connection note...")
	typer := stealth.NewTyper(page,
		c.config.RateLimits.TypingDelayMsMin,
		c.config.RateLimits.TypingDelayMsMax,
		c.config.Stealth.TypingSimulation.TypoProbability,
	)
	
	if err := typer.TypeIntoElement(noteTextarea, note); err != nil {
		return fmt.Errorf("failed to type note: %w", err)
	}
	
	logger.Info("✓ Connection note typed successfully")
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// clickSendButton finds and clicks the Send button in the note modal
func (c *Connector) clickSendButton(page *rod.Page) error {
	logger.Debug("Looking for Send button in note modal...")
	
	// Try multiple selectors for Send button
	var sendButton *rod.Element
	var err error
	
	selectors := []string{
		"button[aria-label*='Send invitation']",
		"button[aria-label*='Send now']",
		"button[aria-label*='Send']",
	}
	
	for i, selector := range selectors {
		logger.Debugf("Trying Send button selector %d: %s", i+1, selector)
		sendButton, err = page.Timeout(time.Second * 3).Element(selector)
		if err == nil {
			logger.Infof("✓ Found Send button with selector: %s", selector)
			break
		}
	}
	
	// Fallback: scan all buttons for "Send"
	if err != nil {
		logger.Info("Direct selectors failed, scanning all buttons for 'Send'...")
		buttons, err := page.Elements("button")
		if err != nil {
			return fmt.Errorf("failed to get buttons: %w", err)
		}
		
		for _, btn := range buttons {
			visible, _ := btn.Visible()
			if !visible {
				continue
			}
			
			text, err := btn.Text()
			if err != nil {
				continue
			}
			text = strings.TrimSpace(text)
			
			ariaLabel, _ := btn.Attribute("aria-label")
			ariaLabelStr := ""
			if ariaLabel != nil {
				ariaLabelStr = *ariaLabel
			}
			
			textLower := strings.ToLower(text)
			ariaLower := strings.ToLower(ariaLabelStr)
			
			// Look for blue "Send" button (primary button)
			if textLower == "send" || strings.Contains(ariaLower, "send") {
				// Check if it's a primary button (blue)
				className, _ := btn.Attribute("class")
				classStr := ""
				if className != nil {
					classStr = *className
				}
				
				if strings.Contains(classStr, "primary") {
					logger.Infof("✓ Found Send button: text='%s', aria-label='%s'", text, ariaLabelStr)
					sendButton = btn
					break
				}
			}
		}
		
		if sendButton == nil {
			return fmt.Errorf("send button not found")
		}
	}

	c.timing.ShortPause()

	// Click send button
	logger.Info("Clicking Send button...")
	err = sendButton.Click(proto.InputMouseButtonLeft, 1)
	if err != nil {
		logger.Warnf("Direct click failed, trying MustClick: %v", err)
		sendButton.MustClick()
	}
	logger.Info("✓ Send button clicked")

	// Wait for request to be sent
	logger.Info("Waiting for connection request to be processed...")
	time.Sleep(3 * time.Second)

	return nil
}

// extractProfileInfo extracts information from a profile page
func (c *Connector) extractProfileInfo(page *rod.Page) *models.TemplateData {
	data := &models.TemplateData{}

	// Extract name with timeout
	nameElement, err := page.Timeout(time.Second * 3).Element("h1.text-heading-xlarge")
	if err == nil {
		if name, err := nameElement.Text(); err == nil {
			data.FullName = strings.TrimSpace(name)

			// Split into first and last name
			parts := strings.Fields(data.FullName)
			if len(parts) > 0 {
				data.FirstName = parts[0]
			}
			if len(parts) > 1 {
				data.LastName = parts[len(parts)-1]
			}
		}
	}

	// Extract title with timeout
	titleElement, err := page.Timeout(time.Second * 2).Element("div.text-body-medium")
	if err == nil {
		if title, err := titleElement.Text(); err == nil {
			data.Title = strings.TrimSpace(title)
		}
	}

	// Extract company with timeout
	companyElement, err := page.Timeout(time.Second * 2).Element("span.text-body-small")
	if err == nil {
		if company, err := companyElement.Text(); err == nil {
			data.Company = strings.TrimSpace(company)
		}
	}

	logger.Debugf("Extracted profile info: %+v", data)
	return data
}

// generateNote generates a personalized connection note
func (c *Connector) generateNote(data *models.TemplateData) (string, error) {
	if len(c.config.Connection.NoteTemplates) == 0 {
		return "", fmt.Errorf("no note templates configured")
	}

	// Choose random template
	templateStr := utils.RandomChoice(c.config.Connection.NoteTemplates)

	// Parse and execute template
	tmpl, err := template.New("note").Parse(templateStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	note := buf.String()

	// Ensure note is within LinkedIn's character limit (300 characters)
	if len(note) > 300 {
		note = note[:297] + "..."
	}

	return note, nil
}

// saveConnectionRequest saves the connection request to database
func (c *Connector) saveConnectionRequest(profileURL string, profileInfo *models.TemplateData) error {
	// Get or create profile
	profile, err := c.storage.GetProfile(profileURL)
	if err != nil {
		return err
	}

	if profile == nil {
		profile = &models.Profile{
			ProfileURL: profileURL,
			Name:       profileInfo.FullName,
			Title:      profileInfo.Title,
			Company:    profileInfo.Company,
		}
		if err := c.storage.SaveProfile(profile); err != nil {
			return err
		}
	}

	// Generate note for record
	note, _ := c.generateNote(profileInfo)

	// Save connection request
	request := &models.ConnectionRequest{
		ProfileID:  profile.ID,
		ProfileURL: profileURL,
		Note:       note,
		Status:     "pending",
		SentAt:     time.Now(),
	}

	return c.storage.SaveConnectionRequest(request)
}

// SendBulkConnectionRequests sends connection requests to multiple profiles
func (c *Connector) SendBulkConnectionRequests(profileURLs []string) (int, error) {
	logger.Infof("Sending bulk connection requests to %d profiles", len(profileURLs))

	successCount := 0
	failCount := 0

	for i, profileURL := range profileURLs {
		// Check if we can still send connections
		canSend, reason, err := c.scheduler.CanSendConnection()
		if err != nil {
			return successCount, fmt.Errorf("failed to check rate limits: %w", err)
		}
		if !canSend {
			logger.Warnf("Stopping bulk send: %s", reason)
			break
		}

		// Send connection request
		if err := c.SendConnectionRequest(profileURL); err != nil {
			logger.Errorf("Failed to send connection to %s: %v", profileURL, err)
			failCount++
			continue
		}

		successCount++
		logger.Infof("Progress: %d/%d (success: %d, failed: %d)", i+1, len(profileURLs), successCount, failCount)

		// Take cooldown after every N requests
		if c.scheduler.ShouldTakeCooldown(successCount, 10) {
			logger.Info("Taking cooldown break")
			c.timing.BurstDelay()
		}
	}

	logger.Infof("Bulk send completed: %d successful, %d failed", successCount, failCount)
	return successCount, nil
}
