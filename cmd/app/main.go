package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"linkedin-automation-poc/internal/auth"
	"linkedin-automation-poc/internal/browser"
	"linkedin-automation-poc/internal/config"
	"linkedin-automation-poc/internal/connect"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/messaging"
	"linkedin-automation-poc/internal/models"
	"linkedin-automation-poc/internal/scheduler"
	"linkedin-automation-poc/internal/search"
	"linkedin-automation-poc/internal/storage"
)

func main() {
	printBanner()

	// Load configuration
	cfg, err := config.Load("config.yaml")
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	if err := logger.Init(cfg.Logging.Level, cfg.Logging.File, cfg.Logging.Console); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	logger.Info("=== LinkedIn Automation POC Started ===")
	logger.Warn("⚠️  EDUCATIONAL USE ONLY - NOT FOR PRODUCTION")

	// Initialize storage
	store, err := storage.New(cfg.Storage.DatabasePath)
	if err != nil {
		logger.Fatalf("Failed to initialize storage: %v", err)
	}
	defer store.Close()

	// Initialize browser
	browserMgr := browser.NewManager(cfg)
	if err := browserMgr.Initialize(); err != nil {
		logger.Fatalf("Failed to initialize browser: %v", err)
	}
	defer browserMgr.Close()

	// Create new page
	if _, err := browserMgr.NewPage(); err != nil {
		logger.Fatalf("Failed to create browser page: %v", err)
	}

	// Initialize scheduler
	sched := scheduler.New(cfg, store)

	// Initialize authenticator
	authenticator := auth.New(cfg, browserMgr)

	// Setup graceful shutdown
	setupGracefulShutdown(browserMgr, store)

	// Perform login
	logger.Info("Attempting to login...")
	checkpoint, err := authenticator.RetryLogin()
	if err != nil {
		if checkpoint != models.CheckpointNone {
			// Checkpoint detected - handle gracefully
			store.IncrementCheckpointsHit()
			authenticator.HandleCheckpoint(checkpoint)
			logger.Fatal("Exiting due to security checkpoint")
		}
		logger.Fatalf("Login failed: %v", err)
	}

	logger.Info("✓ Login successful")

	// Wait for business hours if needed
	sched.WaitForBusinessHours()

	// Initialize components
	searcher := search.New(cfg, browserMgr, store)
	connector := connect.New(cfg, browserMgr, store, sched)
	messenger := messaging.New(cfg, browserMgr, store, sched)

	// Execute automation workflow
	if err := runAutomationWorkflow(cfg, searcher, connector, messenger, sched); err != nil {
		logger.Errorf("Automation workflow failed: %v", err)
		os.Exit(1)
	}

	logger.Info("=== LinkedIn Automation POC Completed ===")
	sched.LogStats()
}

// runAutomationWorkflow executes the main automation workflow
func runAutomationWorkflow(
	cfg *config.Config,
	searcher *search.Searcher,
	connector *connect.Connector,
	messenger *messaging.Messenger,
	sched *scheduler.Scheduler,
) error {
	logger.Info("Starting automation workflow")

	// Step 1: Search for profiles
	logger.Info("Step 1: Searching for profiles")
	searchParams := models.SearchParams{
		JobTitles:  cfg.Search.JobTitles,
		Companies:  cfg.Search.Companies,
		Locations:  cfg.Search.Locations,
		Keywords:   cfg.Search.Keywords,
		MaxResults: cfg.Search.MaxResults,
	}

	profiles, err := searcher.Search(searchParams)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	logger.Infof("✓ Found %d profiles", len(profiles))

	if len(profiles) == 0 {
		logger.Warn("No profiles found, exiting")
		return nil
	}

	// Step 2: Send connection requests
	logger.Info("Step 2: Sending connection requests")

	// Check remaining quota
	remaining, err := sched.GetRemainingConnections()
	if err != nil {
		return fmt.Errorf("failed to get remaining connections: %w", err)
	}

	logger.Infof("Daily connection quota: %d remaining", remaining)

	if remaining == 0 {
		logger.Warn("Daily connection limit reached, skipping connections")
	} else {
		// Limit profiles to remaining quota
		if len(profiles) > remaining {
			profiles = profiles[:remaining]
		}

		successCount, err := connector.SendBulkConnectionRequests(profiles)
		if err != nil {
			logger.Errorf("Bulk connection requests failed: %v", err)
		}

		logger.Infof("✓ Sent %d connection requests", successCount)
	}

	// Step 3: Send follow-up messages (if enabled)
	if cfg.Messaging.Enabled {
		logger.Info("Step 3: Sending follow-up messages")

		// Get profiles that need follow-up
		followUps, err := messenger.GetPendingFollowUps()
		if err != nil {
			return fmt.Errorf("failed to get pending follow-ups: %w", err)
		}

		if len(followUps) == 0 {
			logger.Info("No pending follow-ups")
		} else {
			// Check remaining quota
			remaining, err := sched.GetRemainingMessages()
			if err != nil {
				return fmt.Errorf("failed to get remaining messages: %w", err)
			}

			logger.Infof("Daily message quota: %d remaining", remaining)

			if remaining == 0 {
				logger.Warn("Daily message limit reached, skipping messages")
			} else {
				// Limit to remaining quota
				if len(followUps) > remaining {
					followUps = followUps[:remaining]
				}

				successCount, err := messenger.SendBulkMessages(followUps)
				if err != nil {
					logger.Errorf("Bulk messages failed: %v", err)
				}

				logger.Infof("✓ Sent %d follow-up messages", successCount)
			}
		}
	}

	logger.Info("Workflow completed successfully")
	return nil
}

// setupGracefulShutdown sets up handlers for graceful shutdown
func setupGracefulShutdown(browserMgr *browser.Manager, store *storage.Storage) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Received shutdown signal, cleaning up...")

		if browserMgr != nil {
			browserMgr.Close()
		}

		if store != nil {
			store.Close()
		}

		logger.Info("Cleanup completed, exiting")
		os.Exit(0)
	}()
}

// printBanner prints the application banner
func printBanner() {
	banner := `
╔═══════════════════════════════════════════════════════════╗
║                                                           ║
║        LinkedIn Automation POC                            ║
║        Educational Demonstration Only                     ║
║                                                           ║
║        ⚠️  NOT FOR PRODUCTION USE                         ║
║        ⚠️  MAY VIOLATE LINKEDIN TERMS OF SERVICE          ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝
`
	fmt.Println(banner)
}
