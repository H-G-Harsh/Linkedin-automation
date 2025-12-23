package stealth

import (
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/utils"
)

// Scroller handles human-like scrolling behavior
type Scroller struct {
	page *rod.Page
}

// NewScroller creates a new scroller
func NewScroller(page *rod.Page) *Scroller {
	return &Scroller{page: page}
}

// ScrollToElement scrolls to make an element visible
func (s *Scroller) ScrollToElement(element *rod.Element) error {
	logger.Debug("Scrolling to element")

	// Scroll element into view with smooth behavior
	if err := element.ScrollIntoView(); err != nil {
		return fmt.Errorf("failed to scroll to element: %w", err)
	}

	// Add small delay after scroll
	time.Sleep(time.Duration(utils.RandomInt(300, 800)) * time.Millisecond)

	// Sometimes scroll a bit more for realism
	if utils.RandomBool(0.3) {
		s.SmallScroll()
	}

	return nil
}

// RandomScroll performs a random scroll action
func (s *Scroller) RandomScroll() error {
	scrollType := utils.RandomInt(1, 3)

	switch scrollType {
	case 1:
		return s.ScrollDown()
	case 2:
		return s.ScrollUp()
	case 3:
		return s.SmallScroll()
	}

	return nil
}

// ScrollDown scrolls down the page
func (s *Scroller) ScrollDown() error {
	logger.Debug("Scrolling down")

	// Get current scroll position
	currentY, err := s.getScrollY()
	if err != nil {
		return err
	}

	// Calculate scroll distance (random portion of viewport)
	scrollDistance := utils.RandomInt(200, 600)
	targetY := currentY + scrollDistance

	return s.smoothScrollTo(targetY)
}

// ScrollUp scrolls up the page
func (s *Scroller) ScrollUp() error {
	logger.Debug("Scrolling up")

	currentY, err := s.getScrollY()
	if err != nil {
		return err
	}

	scrollDistance := utils.RandomInt(200, 400)
	targetY := currentY - scrollDistance
	if targetY < 0 {
		targetY = 0
	}

	return s.smoothScrollTo(targetY)
}

// SmallScroll performs a small scroll adjustment
func (s *Scroller) SmallScroll() error {
	logger.Debug("Small scroll adjustment")

	currentY, err := s.getScrollY()
	if err != nil {
		return err
	}

	// Small random adjustment
	adjustment := utils.RandomInt(-100, 100)
	targetY := currentY + adjustment
	if targetY < 0 {
		targetY = 0
	}

	return s.smoothScrollTo(targetY)
}

// ScrollToTop scrolls to the top of the page
func (s *Scroller) ScrollToTop() error {
	logger.Debug("Scrolling to top")
	return s.smoothScrollTo(0)
}

// ScrollToBottom scrolls to the bottom of the page
func (s *Scroller) ScrollToBottom() error {
	logger.Debug("Scrolling to bottom")

	// Get page height
	height, err := s.getPageHeight()
	if err != nil {
		return err
	}

	return s.smoothScrollTo(height)
}

// smoothScrollTo performs smooth scrolling to a target Y position
func (s *Scroller) smoothScrollTo(targetY int) error {
	currentY, err := s.getScrollY()
	if err != nil {
		return err
	}

	distance := targetY - currentY
	if distance == 0 {
		return nil
	}

	// Number of steps for smooth scrolling
	steps := utils.RandomInt(10, 20)
	stepSize := distance / steps

	for i := 0; i < steps; i++ {
		currentY += stepSize

		// Execute scroll
		script := fmt.Sprintf("window.scrollTo({top: %d, behavior: 'smooth'})", currentY)
		if _, err := s.page.Eval(script); err != nil {
			return fmt.Errorf("failed to scroll: %w", err)
		}

		// Small delay between steps
		time.Sleep(time.Duration(utils.RandomInt(30, 80)) * time.Millisecond)
	}

	// Final scroll to exact position
	script := fmt.Sprintf("window.scrollTo({top: %d, behavior: 'smooth'})", targetY)
	if _, err := s.page.Eval(script); err != nil {
		return fmt.Errorf("failed to scroll: %w", err)
	}

	// Wait for scroll to complete
	time.Sleep(time.Duration(utils.RandomInt(200, 500)) * time.Millisecond)

	return nil
}

// getScrollY gets the current scroll Y position
func (s *Scroller) getScrollY() (int, error) {
	result, err := s.page.Eval("window.pageYOffset || document.documentElement.scrollTop")
	if err != nil {
		return 0, err
	}
	return result.Value.Int(), nil
}

// getPageHeight gets the total page height
func (s *Scroller) getPageHeight() (int, error) {
	result, err := s.page.Eval("document.documentElement.scrollHeight")
	if err != nil {
		return 0, err
	}
	return result.Value.Int(), nil
}

// ReadingScroll simulates scrolling while reading
func (s *Scroller) ReadingScroll() error {
	logger.Debug("Simulating reading scroll behavior")

	// Scroll down in small increments
	numScrolls := utils.RandomInt(3, 7)

	for i := 0; i < numScrolls; i++ {
		if err := s.ScrollDown(); err != nil {
			return err
		}

		// Pause as if reading
		readingTime := utils.RandomDuration(2*time.Second, 5*time.Second)
		time.Sleep(readingTime)

		// Occasionally scroll back up slightly
		if utils.RandomBool(0.3) {
			s.SmallScroll()
		}
	}

	return nil
}

// LazyScroll simulates lazy/casual scrolling
func (s *Scroller) LazyScroll() error {
	logger.Debug("Lazy scrolling")

	// Random number of scroll actions
	actions := utils.RandomInt(2, 5)

	for i := 0; i < actions; i++ {
		if err := s.RandomScroll(); err != nil {
			return err
		}

		// Longer pauses between scrolls
		time.Sleep(utils.RandomDuration(1*time.Second, 4*time.Second))
	}

	return nil
}
