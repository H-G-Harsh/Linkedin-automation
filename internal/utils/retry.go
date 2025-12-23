package utils

import (
	"fmt"
	"time"

	"linkedin-automation-poc/internal/logger"
)

// RetryConfig defines retry behavior
type RetryConfig struct {
	MaxAttempts int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
}

// DefaultRetryConfig returns sensible defaults
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Second,
		MaxDelay:     30 * time.Second,
		Multiplier:   2.0,
	}
}

// Retry executes a function with exponential backoff
func Retry(operation func() error, config RetryConfig, operationName string) error {
	var lastErr error
	delay := config.InitialDelay

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		logger.Debugf("Attempt %d/%d for operation: %s", attempt, config.MaxAttempts, operationName)

		err := operation()
		if err == nil {
			if attempt > 1 {
				logger.Infof("Operation '%s' succeeded on attempt %d", operationName, attempt)
			}
			return nil
		}

		lastErr = err
		logger.Warnf("Operation '%s' failed on attempt %d: %v", operationName, attempt, err)

		if attempt < config.MaxAttempts {
			logger.Debugf("Waiting %v before retry...", delay)
			time.Sleep(delay)

			// Calculate next delay with exponential backoff
			delay = time.Duration(float64(delay) * config.Multiplier)
			if delay > config.MaxDelay {
				delay = config.MaxDelay
			}
		}
	}

	return fmt.Errorf("operation '%s' failed after %d attempts: %w", operationName, config.MaxAttempts, lastErr)
}

// RetryWithResult executes a function with exponential backoff and returns a result
func RetryWithResult[T any](operation func() (T, error), config RetryConfig, operationName string) (T, error) {
	var result T
	var lastErr error
	delay := config.InitialDelay

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		logger.Debugf("Attempt %d/%d for operation: %s", attempt, config.MaxAttempts, operationName)

		res, err := operation()
		if err == nil {
			if attempt > 1 {
				logger.Infof("Operation '%s' succeeded on attempt %d", operationName, attempt)
			}
			return res, nil
		}

		lastErr = err
		logger.Warnf("Operation '%s' failed on attempt %d: %v", operationName, attempt, err)

		if attempt < config.MaxAttempts {
			logger.Debugf("Waiting %v before retry...", delay)
			time.Sleep(delay)

			delay = time.Duration(float64(delay) * config.Multiplier)
			if delay > config.MaxDelay {
				delay = config.MaxDelay
			}
		}
	}

	return result, fmt.Errorf("operation '%s' failed after %d attempts: %w", operationName, config.MaxAttempts, lastErr)
}
