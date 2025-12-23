package stealth

import (
	"time"

	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/utils"
)

// TimingController manages randomized delays and think time
type TimingController struct {
	minDelay time.Duration
	maxDelay time.Duration
}

// NewTimingController creates a new timing controller
func NewTimingController(minDelayMs, maxDelayMs int) *TimingController {
	return &TimingController{
		minDelay: time.Duration(minDelayMs) * time.Millisecond,
		maxDelay: time.Duration(maxDelayMs) * time.Millisecond,
	}
}

// RandomDelay waits for a random duration between min and max
func (t *TimingController) RandomDelay() {
	delay := utils.RandomDuration(t.minDelay, t.maxDelay)
	logger.Debugf("Random delay: %v", delay)
	time.Sleep(delay)
}

// ThinkTime simulates human thinking/decision time
func (t *TimingController) ThinkTime() {
	// Longer delay to simulate reading/thinking
	thinkDelay := utils.RandomDuration(1*time.Second, 5*time.Second)
	logger.Debugf("Think time: %v", thinkDelay)
	time.Sleep(thinkDelay)
}

// ShortPause adds a brief pause (for micro-interactions)
func (t *TimingController) ShortPause() {
	pause := utils.RandomDuration(200*time.Millisecond, 800*time.Millisecond)
	logger.Debugf("Short pause: %v", pause)
	time.Sleep(pause)
}

// ReadingTime simulates time spent reading content
func (t *TimingController) ReadingTime(wordCount int) {
	// Average reading speed: 200-250 words per minute
	wordsPerSecond := utils.RandomFloat(3.0, 4.5)
	readingTime := time.Duration(float64(wordCount)/wordsPerSecond) * time.Second

	// Add some variance
	readingTime = utils.Jitter(readingTime, 0.3)

	logger.Debugf("Reading time for %d words: %v", wordCount, readingTime)
	time.Sleep(readingTime)
}

// PageLoadWait waits for page to load with human-like patience
func (t *TimingController) PageLoadWait() {
	// Humans don't interact immediately after page load
	wait := utils.RandomDuration(1*time.Second, 3*time.Second)
	logger.Debugf("Page load wait: %v", wait)
	time.Sleep(wait)
}

// ActionDelay adds delay between actions with variance
func (t *TimingController) ActionDelay() {
	delay := utils.RandomDuration(t.minDelay, t.maxDelay)
	// Add jitter for non-uniform timing
	delay = utils.Jitter(delay, 0.2)
	logger.Debugf("Action delay: %v", delay)
	time.Sleep(delay)
}

// BurstDelay adds a longer delay after burst of actions
func (t *TimingController) BurstDelay() {
	// Longer delay to avoid pattern detection
	delay := utils.RandomDuration(10*time.Second, 30*time.Second)
	logger.Debugf("Burst cooldown delay: %v", delay)
	time.Sleep(delay)
}

// MicroDelay adds tiny random delays (for typing, scrolling)
func (t *TimingController) MicroDelay() {
	delay := utils.RandomDuration(10*time.Millisecond, 100*time.Millisecond)
	time.Sleep(delay)
}

// ExponentialBackoff implements exponential backoff with jitter
func (t *TimingController) ExponentialBackoff(attempt int, baseDelay time.Duration) {
	// Calculate exponential delay: baseDelay * 2^attempt
	delay := baseDelay * time.Duration(1<<uint(attempt))

	// Cap at max delay
	if delay > t.maxDelay*5 {
		delay = t.maxDelay * 5
	}

	// Add jitter to prevent thundering herd
	delay = utils.Jitter(delay, 0.5)

	logger.Debugf("Exponential backoff (attempt %d): %v", attempt, delay)
	time.Sleep(delay)
}

// RandomWait waits for a completely random duration (for unpredictability)
func (t *TimingController) RandomWait(minSeconds, maxSeconds int) {
	delay := utils.RandomDuration(
		time.Duration(minSeconds)*time.Second,
		time.Duration(maxSeconds)*time.Second,
	)
	logger.Debugf("Random wait: %v", delay)
	time.Sleep(delay)
}
