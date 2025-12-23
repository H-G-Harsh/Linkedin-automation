# LinkedIn Automation POC

⚠️ **EDUCATIONAL DEMONSTRATION ONLY - NOT FOR PRODUCTION USE**

This is a proof-of-concept project demonstrating advanced browser automation patterns, anti-detection techniques, and clean Go architecture. It is designed for learning purposes only.

## 📹 Demonstration Video

**[Watch the Full Demonstration Video](#)** *(Link to be added after recording)*

The video walkthrough covers:
- Complete setup and configuration
- Dependency installation and build process
- Live demonstration of all features
- Stealth techniques in action
- Database and logging inspection
- Architecture overview
- Troubleshooting guidance

See [VIDEO_GUIDE.md](VIDEO_GUIDE.md) for the complete recording guide and script.

## ⚠️ Important Disclaimers

- **Educational Purpose Only**: This project is for demonstration and learning
- **No Security Bypass**: Does not attempt to bypass captchas, 2FA, or security measures
- **Graceful Failure**: Detects security checkpoints and exits safely
- **Terms of Service**: Using automation tools may violate LinkedIn's Terms of Service
- **No Warranty**: Use at your own risk

## Architecture Overview

```
linkedin-automation-poc/
├── cmd/app/              # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── logger/          # Structured logging
│   ├── browser/         # Rod browser initialization
│   ├── stealth/         # Anti-detection techniques
│   │   ├── mouse.go     # Bezier curve mouse movement
│   │   ├── timing.go    # Randomized delays
│   │   ├── fingerprint.go # Browser fingerprint masking
│   │   ├── scrolling.go # Human-like scrolling
│   │   └── typing.go    # Realistic typing simulation
│   ├── auth/            # Authentication & session management
│   ├── search/          # Profile search functionality
│   ├── connect/         # Connection request handling
│   ├── messaging/       # Follow-up messaging
│   ├── storage/         # SQLite persistence
│   ├── scheduler/       # Rate limiting & business hours
│   ├── models/          # Shared data structures
│   └── utils/           # Retry logic & helpers
└── data/                # Runtime data (cookies, database)
```

## Features

### Core Functionality
- ✅ LinkedIn authentication with cookie persistence
- ✅ Profile search with pagination
- ✅ Connection request automation
- ✅ Follow-up messaging
- ✅ SQLite-based tracking
- ✅ Rate limiting and daily quotas

### Stealth & Anti-Detection (10+ Techniques)

**Mandatory Features:**
1. **Human-like Mouse Movement** - Bezier curves with variable speed and overshoot
2. **Randomized Timing** - Non-deterministic delays between actions
3. **Browser Fingerprint Masking** - Custom UA, viewport, navigator.webdriver removal

**Additional Features:**
4. **Random Scrolling** - Natural page scrolling behavior
5. **Realistic Typing** - Variable speed with typos and corrections
6. **Mouse Hovering** - Idle mouse wandering and element hovering
7. **Business Hours** - Only operates during configured hours
8. **Rate Limiting** - Enforced cooldown periods
9. **Think Time** - Random pauses simulating human decision-making
10. **Viewport Randomization** - Different window sizes per session

## Setup Instructions

### Prerequisites
- Go 1.21 or higher
- Chrome/Chromium browser (installed automatically by Rod)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd linkedin-automation-poc
```

2. Install dependencies:
```bash
go mod download
```

3. Create required directories:
```bash
mkdir -p data logs
```

4. Configure environment:
```bash
cp .env.example .env
# Edit .env with your credentials (EDUCATIONAL USE ONLY)
```

5. Review and customize `config.yaml` as needed

### Building

```bash
go build -o linkedin-bot ./cmd/app
```

### Running

```bash
# Run with default config
./linkedin-bot

# Or use go run
go run ./cmd/app/main.go
```

## Configuration

### Environment Variables (.env)
- `LINKEDIN_EMAIL` - Your LinkedIn email (required)
- `LINKEDIN_PASSWORD` - Your LinkedIn password (required)
- `HEADLESS` - Run browser in headless mode (default: false)
- `MAX_CONNECTIONS_PER_DAY` - Daily connection limit (default: 50)
- `LOG_LEVEL` - Logging level: debug, info, warn, error (default: info)

### YAML Configuration (config.yaml)
- **Browser Settings**: Timeout, viewport, user data directory
- **Rate Limits**: Action delays, daily quotas
- **Business Hours**: Operating time windows
- **Search Parameters**: Job titles, companies, locations, keywords
- **Templates**: Connection notes and messages
- **Stealth Settings**: Enable/disable specific techniques

## How Stealth Mechanisms Work

### 1. Human-like Mouse Movement
Uses Bezier curves to simulate natural mouse trajectories:
- Multiple control points for curved paths
- Variable speed (acceleration/deceleration)
- Random overshoot with micro-corrections
- Jitter and noise for realism

### 2. Randomized Timing
Prevents pattern detection:
- Random delays between actions (2-8 seconds default)
- Variable "think time" before decisions
- Non-uniform wait periods
- Exponential backoff on retries

### 3. Browser Fingerprint Masking
Reduces automation detection:
- Custom user agent strings
- Random viewport dimensions
- Removes `navigator.webdriver` flag
- Timezone and language consistency

### 4. Realistic Typing
Simulates human typing patterns:
- Variable keystroke delays (50-150ms)
- Random typos with corrections
- Occasional pauses mid-word
- Natural rhythm variations

### 5. Random Scrolling
Natural page interaction:
- Scrolls before clicking elements
- Variable scroll distances
- Smooth scrolling with easing
- Random scroll-back behavior

### 6. Business Hours Enforcement
Mimics human work patterns:
- Only operates during configured hours
- Timezone-aware scheduling
- Automatic pause/resume

## Safety Features

### Checkpoint Detection
The bot automatically detects and handles:
- Login failures
- CAPTCHA challenges
- 2FA prompts
- Security verification pages
- Rate limit warnings

When detected, the bot:
1. Logs the checkpoint type
2. Saves current state
3. Exits gracefully
4. Does NOT attempt bypass

### Rate Limiting
Built-in protections:
- Daily connection quotas
- Daily message quotas
- Minimum delays between actions
- Cooldown periods after bulk actions

## Project Structure Details

### `/cmd/app/main.go`
Application entry point - orchestrates all components

### `/internal/config`
Configuration loading with validation and environment overrides

### `/internal/logger`
Structured logging with levels and context

### `/internal/browser`
Rod browser initialization with stealth setup

### `/internal/stealth`
Anti-detection techniques implementation

### `/internal/auth`
Login flow, cookie management, checkpoint detection

### `/internal/search`
Profile search with pagination and deduplication

### `/internal/connect`
Connection request handling with note templates

### `/internal/messaging`
Follow-up messaging system

### `/internal/storage`
SQLite schema and data persistence

### `/internal/scheduler`
Rate limiting and business hours enforcement

## Development

### Running Tests
```bash
go test ./...
```

### Code Quality
```bash
# Format code
go fmt ./...

# Lint
golangci-lint run

# Vet
go vet ./...
```

## Troubleshooting

### Browser doesn't launch
- Ensure Chrome/Chromium is installed
- Check `HEADLESS` setting in .env
- Review logs for Rod initialization errors

### Login fails
- Verify credentials in .env
- Check for CAPTCHA or 2FA (bot will detect and exit)
- Review logs for specific error messages

### Rate limiting
- Adjust delays in config.yaml
- Reduce daily quotas
- Enable business hours restriction

## Legal & Ethical Considerations

- **Terms of Service**: Automation may violate LinkedIn's ToS
- **Privacy**: Respect user privacy and data protection laws
- **Rate Limiting**: Excessive requests may result in account restrictions
- **Educational Use**: This project is for learning purposes only

## License

MIT License - See LICENSE file for details

## Contributing

This is an educational project. Contributions that improve code quality, architecture, or educational value are welcome.

## Disclaimer

This software is provided "as is" without warranty. The authors are not responsible for any misuse or consequences of using this software. Always respect platform terms of service and applicable laws.
