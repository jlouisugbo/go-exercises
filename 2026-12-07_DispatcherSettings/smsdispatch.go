// Package smsdispatch builds the dispatcher that the SMS gateway's workers
// use to send outbound text messages.
package smsdispatch

import (
	"os"
	"time"
)

// Settings is what a caller passes in to configure a dispatcher. Anything
// left out falls back to a default.
type Settings struct {
	MaxRetries      int           // retries after a failed send
	RetryBackoff    time.Duration // wait between retries
	RateLimitPerSec int           // most messages sent per second
	SenderID        string        // the "from" name shown on the handset
}

// Dispatcher holds the settings a gateway worker actually runs with.
type Dispatcher struct {
	maxRetries      int
	retryBackoff    time.Duration
	rateLimitPerSec int
	senderID        string
}

// NewDispatcher builds a dispatcher from s, filling in defaults for
// anything the caller didn't set.
func NewDispatcher(s Settings) *Dispatcher {
	if s.MaxRetries == 0 {
		s.MaxRetries = 3
	}
	if s.RetryBackoff == 0 {
		s.RetryBackoff = 2 * time.Second
	}
	if s.RateLimitPerSec == 0 {
		s.RateLimitPerSec = 10
	}
	if s.SenderID == "" {
		s.SenderID = os.Getenv("SMS_SENDER_ID")
		if s.SenderID == "" {
			s.SenderID = "ACME"
		}
	}

	return &Dispatcher{
		maxRetries:      s.MaxRetries,
		retryBackoff:    s.RetryBackoff,
		rateLimitPerSec: s.RateLimitPerSec,
		senderID:        s.SenderID,
	}
}
