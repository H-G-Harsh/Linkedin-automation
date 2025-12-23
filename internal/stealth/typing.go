package stealth

import (
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/utils"
)

// Typer handles human-like typing simulation
type Typer struct {
	page             *rod.Page
	minDelay         time.Duration
	maxDelay         time.Duration
	typoProbability  float64
}

// NewTyper creates a new typer
func NewTyper(page *rod.Page, minDelayMs, maxDelayMs int, typoProbability float64) *Typer {
	return &Typer{
		page:            page,
		minDelay:        time.Duration(minDelayMs) * time.Millisecond,
		maxDelay:        time.Duration(maxDelayMs) * time.Millisecond,
		typoProbability: typoProbability,
	}
}

// TypeIntoElement types text into an element with human-like behavior
func (t *Typer) TypeIntoElement(element *rod.Element, text string) error {
	logger.Debugf("Typing text: %s", text)

	// Click on element first
	if err := element.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return err
	}

	// Small delay after click
	time.Sleep(utils.RandomDuration(100*time.Millisecond, 300*time.Millisecond))

	// Clear existing text
	if err := element.SelectAllText(); err != nil {
		logger.Warn("Failed to select all text, continuing anyway")
	}

	// Type the text
	return t.TypeText(text)
}

// TypeText types text with human-like characteristics
func (t *Typer) TypeText(text string) error {
	words := strings.Fields(text)

	for wordIdx, word := range words {
		// Type the word character by character
		for charIdx, char := range word {
			// Simulate typo
			if utils.RandomBool(t.typoProbability) && charIdx > 0 {
				if err := t.simulateTypo(string(char)); err != nil {
					return err
				}
			} else {
				// Normal character typing
				if err := t.typeCharacter(string(char)); err != nil {
					return err
				}
			}

			// Variable delay between characters
			delay := t.getTypingDelay()
			time.Sleep(delay)
		}

		// Add space after word (except last word)
		if wordIdx < len(words)-1 {
			if err := t.typeCharacter(" "); err != nil {
				return err
			}

			// Longer pause between words
			time.Sleep(utils.RandomDuration(100*time.Millisecond, 300*time.Millisecond))
		}

		// Occasional pause mid-sentence (thinking)
		if utils.RandomBool(0.1) {
			time.Sleep(utils.RandomDuration(500*time.Millisecond, 1500*time.Millisecond))
		}
	}

	return nil
}

// typeCharacter types a single character
func (t *Typer) typeCharacter(char string) error {
	return t.page.Keyboard.Type(input.Key(char[0]))
}

// simulateTypo simulates a typing mistake and correction
func (t *Typer) simulateTypo(correctChar string) error {
	logger.Debug("Simulating typo")

	// Type a wrong character (adjacent key)
	wrongChar := t.getAdjacentKey(correctChar)
	if err := t.typeCharacter(wrongChar); err != nil {
		return err
	}

	// Short pause (realizing mistake)
	time.Sleep(utils.RandomDuration(200*time.Millisecond, 500*time.Millisecond))

	// Backspace
	if err := t.page.Keyboard.Press(input.Backspace); err != nil {
		return err
	}

	// Brief pause before correction
	time.Sleep(utils.RandomDuration(100*time.Millisecond, 300*time.Millisecond))

	// Type correct character
	return t.typeCharacter(correctChar)
}

// getAdjacentKey returns an adjacent key for typo simulation
func (t *Typer) getAdjacentKey(char string) string {
	// Simplified keyboard layout for common typos
	adjacentKeys := map[string][]string{
		"a": {"s", "q", "w", "z"},
		"b": {"v", "g", "h", "n"},
		"c": {"x", "d", "f", "v"},
		"d": {"s", "e", "r", "f", "c", "x"},
		"e": {"w", "r", "d", "s"},
		"f": {"d", "r", "t", "g", "v", "c"},
		"g": {"f", "t", "y", "h", "b", "v"},
		"h": {"g", "y", "u", "j", "n", "b"},
		"i": {"u", "o", "k", "j"},
		"j": {"h", "u", "i", "k", "n", "m"},
		"k": {"j", "i", "o", "l", "m"},
		"l": {"k", "o", "p"},
		"m": {"n", "j", "k"},
		"n": {"b", "h", "j", "m"},
		"o": {"i", "p", "l", "k"},
		"p": {"o", "l"},
		"q": {"w", "a"},
		"r": {"e", "t", "f", "d"},
		"s": {"a", "w", "e", "d", "x", "z"},
		"t": {"r", "y", "g", "f"},
		"u": {"y", "i", "j", "h"},
		"v": {"c", "f", "g", "b"},
		"w": {"q", "e", "s", "a"},
		"x": {"z", "s", "d", "c"},
		"y": {"t", "u", "h", "g"},
		"z": {"a", "s", "x"},
	}

	lowerChar := strings.ToLower(char)
	if adjacent, ok := adjacentKeys[lowerChar]; ok && len(adjacent) > 0 {
		return utils.RandomChoice(adjacent)
	}

	// Default: return the same character
	return char
}

// getTypingDelay returns a variable typing delay
func (t *Typer) getTypingDelay() time.Duration {
	delay := utils.RandomDuration(t.minDelay, t.maxDelay)

	// Occasionally add longer pauses (hesitation)
	if utils.RandomBool(0.05) {
		delay += utils.RandomDuration(200*time.Millisecond, 800*time.Millisecond)
	}

	return delay
}

// PasteText simulates pasting text (faster than typing)
func (t *Typer) PasteText(element *rod.Element, text string) error {
	logger.Debug("Pasting text")

	// Click on element
	if err := element.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return err
	}

	time.Sleep(utils.RandomDuration(100*time.Millisecond, 300*time.Millisecond))

	// Use input method (simulates paste)
	return element.Input(text)
}

// TypeWithBackspace types text with occasional backspaces (natural corrections)
func (t *Typer) TypeWithBackspace(text string) error {
	logger.Debug("Typing with natural corrections")

	for i, char := range text {
		// Type character
		if err := t.typeCharacter(string(char)); err != nil {
			return err
		}

		time.Sleep(t.getTypingDelay())

		// Occasionally backspace and retype (changing mind)
		if utils.RandomBool(0.03) && i > 0 {
			// Backspace a few characters
			numBackspace := utils.RandomInt(1, 3)
			for j := 0; j < numBackspace && i-j >= 0; j++ {
				t.page.Keyboard.Press(input.Backspace)
				time.Sleep(utils.RandomDuration(50*time.Millisecond, 150*time.Millisecond))
			}

			// Pause (thinking)
			time.Sleep(utils.RandomDuration(300*time.Millisecond, 800*time.Millisecond))

			// Retype
			for j := numBackspace - 1; j >= 0; j-- {
				if i-j >= 0 && i-j < len(text) {
					t.typeCharacter(string(text[i-j]))
					time.Sleep(t.getTypingDelay())
				}
			}
		}
	}

	return nil
}
