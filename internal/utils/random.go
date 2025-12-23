package utils

import (
	"math/rand"
	"time"
)

// RandomInt returns a random integer between min and max (inclusive)
func RandomInt(min, max int) int {
	if min >= max {
		return min
	}
	return rand.Intn(max-min+1) + min
}

// RandomFloat returns a random float64 between min and max
func RandomFloat(min, max float64) float64 {
	if min >= max {
		return min
	}
	return min + rand.Float64()*(max-min)
}

// RandomDuration returns a random duration between min and max
func RandomDuration(min, max time.Duration) time.Duration {
	if min >= max {
		return min
	}
	diff := max - min
	return min + time.Duration(rand.Int63n(int64(diff)))
}

// RandomBool returns true with the given probability (0.0 to 1.0)
func RandomBool(probability float64) bool {
	return rand.Float64() < probability
}

// RandomChoice returns a random element from a slice
func RandomChoice[T any](items []T) T {
	if len(items) == 0 {
		var zero T
		return zero
	}
	return items[rand.Intn(len(items))]
}

// ShuffleSlice randomly shuffles a slice in place
func ShuffleSlice[T any](items []T) {
	rand.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})
}

// RandomString generates a random string of given length from charset
func RandomString(length int, charset string) string {
	if charset == "" {
		charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	}
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}
	return string(result)
}

// Jitter adds random jitter to a duration (±percentage)
func Jitter(duration time.Duration, percentage float64) time.Duration {
	if percentage <= 0 {
		return duration
	}
	jitter := float64(duration) * percentage
	offset := RandomFloat(-jitter, jitter)
	return duration + time.Duration(offset)
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
