package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds all application configuration
type Config struct {
	Browser       BrowserConfig       `yaml:"browser"`
	RateLimits    RateLimitsConfig    `yaml:"rate_limits"`
	BusinessHours BusinessHoursConfig `yaml:"business_hours"`
	Search        SearchConfig        `yaml:"search"`
	Connection    ConnectionConfig    `yaml:"connection"`
	Messaging     MessagingConfig     `yaml:"messaging"`
	Storage       StorageConfig       `yaml:"storage"`
	Logging       LoggingConfig       `yaml:"logging"`
	Stealth       StealthConfig       `yaml:"stealth"`
	Credentials   CredentialsConfig   `yaml:"-"` // From env only
}

type BrowserConfig struct {
	Headless    bool          `yaml:"headless"`
	Timeout     int           `yaml:"timeout"`
	UserDataDir string        `yaml:"user_data_dir"`
	Viewport    ViewportConfig `yaml:"viewport"`
}

type ViewportConfig struct {
	MinWidth  int `yaml:"min_width"`
	MaxWidth  int `yaml:"max_width"`
	MinHeight int `yaml:"min_height"`
	MaxHeight int `yaml:"max_height"`
}

type RateLimitsConfig struct {
	MaxConnectionsPerDay int `yaml:"max_connections_per_day"`
	MaxMessagesPerDay    int `yaml:"max_messages_per_day"`
	MinActionDelayMs     int `yaml:"min_action_delay_ms"`
	MaxActionDelayMs     int `yaml:"max_action_delay_ms"`
	TypingDelayMsMin     int `yaml:"typing_delay_ms_min"`
	TypingDelayMsMax     int `yaml:"typing_delay_ms_max"`
}

type BusinessHoursConfig struct {
	Enabled   bool   `yaml:"enabled"`
	StartHour int    `yaml:"start_hour"`
	EndHour   int    `yaml:"end_hour"`
	Timezone  string `yaml:"timezone"`
}

type SearchConfig struct {
	JobTitles  []string `yaml:"job_titles"`
	Companies  []string `yaml:"companies"`
	Locations  []string `yaml:"locations"`
	Keywords   []string `yaml:"keywords"`
	MaxResults int      `yaml:"max_results"`
}

type ConnectionConfig struct {
	SendNote      bool     `yaml:"send_note"`
	NoteTemplates []string `yaml:"note_templates"`
}

type MessagingConfig struct {
	Enabled   bool     `yaml:"enabled"`
	DelayDays int      `yaml:"delay_days"`
	Templates []string `yaml:"templates"`
}

type StorageConfig struct {
	DatabasePath string `yaml:"database_path"`
	CookiePath   string `yaml:"cookie_path"`
}

type LoggingConfig struct {
	Level   string `yaml:"level"`
	File    string `yaml:"file"`
	Console bool   `yaml:"console"`
}

type StealthConfig struct {
	MouseMovement   MouseMovementConfig   `yaml:"mouse_movement"`
	RandomScrolling RandomScrollingConfig `yaml:"random_scrolling"`
	TypingSimulation TypingSimulationConfig `yaml:"typing_simulation"`
	IdleBehavior    IdleBehaviorConfig    `yaml:"idle_behavior"`
}

type MouseMovementConfig struct {
	Enabled              bool    `yaml:"enabled"`
	BezierPoints         int     `yaml:"bezier_points"`
	OvershootProbability float64 `yaml:"overshoot_probability"`
}

type RandomScrollingConfig struct {
	Enabled     bool    `yaml:"enabled"`
	Probability float64 `yaml:"probability"`
}

type TypingSimulationConfig struct {
	Enabled         bool    `yaml:"enabled"`
	TypoProbability float64 `yaml:"typo_probability"`
}

type IdleBehaviorConfig struct {
	Enabled          bool    `yaml:"enabled"`
	HoverProbability float64 `yaml:"hover_probability"`
}

type CredentialsConfig struct {
	Email    string
	Password string
}

// Load reads configuration from YAML file and applies environment overrides
func Load(configPath string) (*Config, error) {
	// Read YAML file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Apply environment variable overrides
	applyEnvOverrides(&cfg)

	// Load credentials from environment
	cfg.Credentials.Email = os.Getenv("LINKEDIN_EMAIL")
	cfg.Credentials.Password = os.Getenv("LINKEDIN_PASSWORD")

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// applyEnvOverrides applies environment variable overrides to config
func applyEnvOverrides(cfg *Config) {
	if val := os.Getenv("HEADLESS"); val != "" {
		cfg.Browser.Headless = strings.ToLower(val) == "true"
	}
	if val := os.Getenv("BROWSER_TIMEOUT"); val != "" {
		if timeout, err := strconv.Atoi(val); err == nil {
			cfg.Browser.Timeout = timeout
		}
	}
	if val := os.Getenv("MAX_CONNECTIONS_PER_DAY"); val != "" {
		if max, err := strconv.Atoi(val); err == nil {
			cfg.RateLimits.MaxConnectionsPerDay = max
		}
	}
	if val := os.Getenv("MAX_MESSAGES_PER_DAY"); val != "" {
		if max, err := strconv.Atoi(val); err == nil {
			cfg.RateLimits.MaxMessagesPerDay = max
		}
	}
	if val := os.Getenv("MIN_ACTION_DELAY_MS"); val != "" {
		if delay, err := strconv.Atoi(val); err == nil {
			cfg.RateLimits.MinActionDelayMs = delay
		}
	}
	if val := os.Getenv("MAX_ACTION_DELAY_MS"); val != "" {
		if delay, err := strconv.Atoi(val); err == nil {
			cfg.RateLimits.MaxActionDelayMs = delay
		}
	}
	if val := os.Getenv("DATABASE_PATH"); val != "" {
		cfg.Storage.DatabasePath = val
	}
	if val := os.Getenv("COOKIE_PATH"); val != "" {
		cfg.Storage.CookiePath = val
	}
	if val := os.Getenv("LOG_LEVEL"); val != "" {
		cfg.Logging.Level = val
	}
	if val := os.Getenv("LOG_FILE"); val != "" {
		cfg.Logging.File = val
	}
	if val := os.Getenv("BUSINESS_HOURS_START"); val != "" {
		if hour, err := strconv.Atoi(val); err == nil {
			cfg.BusinessHours.StartHour = hour
		}
	}
	if val := os.Getenv("BUSINESS_HOURS_END"); val != "" {
		if hour, err := strconv.Atoi(val); err == nil {
			cfg.BusinessHours.EndHour = hour
		}
	}
}

// Validate checks if configuration is valid
func (c *Config) Validate() error {
	if c.Credentials.Email == "" {
		return fmt.Errorf("LINKEDIN_EMAIL is required")
	}
	if c.Credentials.Password == "" {
		return fmt.Errorf("LINKEDIN_PASSWORD is required")
	}
	if c.Browser.Timeout <= 0 {
		return fmt.Errorf("browser timeout must be positive")
	}
	if c.RateLimits.MaxConnectionsPerDay <= 0 {
		return fmt.Errorf("max connections per day must be positive")
	}
	if c.RateLimits.MinActionDelayMs < 0 || c.RateLimits.MaxActionDelayMs < c.RateLimits.MinActionDelayMs {
		return fmt.Errorf("invalid action delay configuration")
	}
	if c.BusinessHours.Enabled {
		if c.BusinessHours.StartHour < 0 || c.BusinessHours.StartHour > 23 {
			return fmt.Errorf("invalid start hour")
		}
		if c.BusinessHours.EndHour < 0 || c.BusinessHours.EndHour > 23 {
			return fmt.Errorf("invalid end hour")
		}
	}
	if c.Storage.DatabasePath == "" {
		return fmt.Errorf("database path is required")
	}
	return nil
}
