package smsdispatch

import (
	"strings"
	"testing"
	"time"
)

// overrides lists the settings a test sets on purpose. A nil field means
// the test didn't set it, so the dispatcher should use its default.
type overrides struct {
	maxRetries      *int
	retryBackoff    *time.Duration
	rateLimitPerSec *int
	senderID        *string
}

// resolved is what a dispatcher ended up running with.
type resolved struct {
	maxRetries      int
	retryBackoff    time.Duration
	rateLimitPerSec int
	senderID        string
}

// ptr returns a pointer to v, for filling in overrides.
func ptr[T any](v T) *T { return &v }

// newDispatcher is expected to change as you refactor — update it to
// match your new API.
func newDispatcher(o overrides) (resolved, error) {
	var s Settings
	if o.maxRetries != nil {
		s.MaxRetries = *o.maxRetries
	}
	if o.retryBackoff != nil {
		s.RetryBackoff = *o.retryBackoff
	}
	if o.rateLimitPerSec != nil {
		s.RateLimitPerSec = *o.rateLimitPerSec
	}
	if o.senderID != nil {
		s.SenderID = *o.senderID
	}

	d := NewDispatcher(s)
	return resolved{
		maxRetries:      d.maxRetries,
		retryBackoff:    d.retryBackoff,
		rateLimitPerSec: d.rateLimitPerSec,
		senderID:        d.senderID,
	}, nil
}

// End of helper — the tests below should not need to change as you refactor. But you are welcome to change them if you find you need to!

func TestNewDispatcher(t *testing.T) {
	t.Setenv("SMS_SENDER_ID", "")

	t.Run("nothing set", func(t *testing.T) {
		got, err := newDispatcher(overrides{})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("retries 3 times", func(t *testing.T) {
			if got.maxRetries != 3 {
				t.Errorf("expected 3, got %d", got.maxRetries)
			}
		})
		t.Run("waits 2 seconds between retries", func(t *testing.T) {
			if got.retryBackoff != 2*time.Second {
				t.Errorf("expected 2s, got %v", got.retryBackoff)
			}
		})
		t.Run("sends at most 10 messages per second", func(t *testing.T) {
			if got.rateLimitPerSec != 10 {
				t.Errorf("expected 10, got %d", got.rateLimitPerSec)
			}
		})
		t.Run("sends as ACME", func(t *testing.T) {
			if got.senderID != "ACME" {
				t.Errorf("expected %q, got %q", "ACME", got.senderID)
			}
		})
	})

	t.Run("every setting given", func(t *testing.T) {
		got, err := newDispatcher(overrides{
			maxRetries:      ptr(5),
			retryBackoff:    ptr(500 * time.Millisecond),
			rateLimitPerSec: ptr(50),
			senderID:        ptr("ACME-VERIFY"),
		})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("keeps the retry count", func(t *testing.T) {
			if got.maxRetries != 5 {
				t.Errorf("expected 5, got %d", got.maxRetries)
			}
		})
		t.Run("keeps the backoff", func(t *testing.T) {
			if got.retryBackoff != 500*time.Millisecond {
				t.Errorf("expected 500ms, got %v", got.retryBackoff)
			}
		})
		t.Run("keeps the rate limit", func(t *testing.T) {
			if got.rateLimitPerSec != 50 {
				t.Errorf("expected 50, got %d", got.rateLimitPerSec)
			}
		})
		t.Run("keeps the sender ID", func(t *testing.T) {
			if got.senderID != "ACME-VERIFY" {
				t.Errorf("expected %q, got %q", "ACME-VERIFY", got.senderID)
			}
		})
	})

	t.Run("sender ID left out with SMS_SENDER_ID set", func(t *testing.T) {
		t.Setenv("SMS_SENDER_ID", "ACME-ALERTS")
		got, _ := newDispatcher(overrides{})

		t.Run("sends as the environment's sender ID", func(t *testing.T) {
			if got.senderID != "ACME-ALERTS" {
				t.Errorf("expected %q, got %q", "ACME-ALERTS", got.senderID)
			}
		})
	})

	t.Run("sender ID given with SMS_SENDER_ID set", func(t *testing.T) {
		t.Setenv("SMS_SENDER_ID", "ACME-ALERTS")
		got, _ := newDispatcher(overrides{senderID: ptr("ACME-VERIFY")})

		t.Run("sends as the given sender ID", func(t *testing.T) {
			if got.senderID != "ACME-VERIFY" {
				t.Errorf("expected %q, got %q", "ACME-VERIFY", got.senderID)
			}
		})
	})
}

// TestBreakingPoint is the README's Breaking Point written down as tests.
// Finish your refactor first, then delete the t.Skip line and make these pass.
func TestBreakingPoint(t *testing.T) {
	t.Skip("Remove this line once your refactor is done, then make the change described in the README's Breaking Point.")

	t.Setenv("SMS_SENDER_ID", "")

	t.Run("retries explicitly turned off", func(t *testing.T) {
		got, err := newDispatcher(overrides{maxRetries: ptr(0)})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("never retries", func(t *testing.T) {
			if got.maxRetries != 0 {
				t.Errorf("expected 0, got %d", got.maxRetries)
			}
		})
	})

	t.Run("backoff explicitly set to zero", func(t *testing.T) {
		got, err := newDispatcher(overrides{retryBackoff: ptr(time.Duration(0))})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("retries immediately", func(t *testing.T) {
			if got.retryBackoff != 0 {
				t.Errorf("expected 0, got %v", got.retryBackoff)
			}
		})
	})

	t.Run("passcode dispatcher", func(t *testing.T) {
		got, err := newDispatcher(overrides{maxRetries: ptr(0), senderID: ptr("ACME-VERIFY")})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("never retries", func(t *testing.T) {
			if got.maxRetries != 0 {
				t.Errorf("expected 0, got %d", got.maxRetries)
			}
		})
		t.Run("sends as the given sender ID", func(t *testing.T) {
			if got.senderID != "ACME-VERIFY" {
				t.Errorf("expected %q, got %q", "ACME-VERIFY", got.senderID)
			}
		})
		t.Run("still gets the default backoff", func(t *testing.T) {
			if got.retryBackoff != 2*time.Second {
				t.Errorf("expected 2s, got %v", got.retryBackoff)
			}
		})
		t.Run("still gets the default rate limit", func(t *testing.T) {
			if got.rateLimitPerSec != 10 {
				t.Errorf("expected 10, got %d", got.rateLimitPerSec)
			}
		})
	})

	rejected := []struct {
		name    string
		o       overrides
		mention string
	}{
		{"rate limit explicitly set to zero", overrides{rateLimitPerSec: ptr(0)}, "rate limit"},
		{"negative rate limit", overrides{rateLimitPerSec: ptr(-5)}, "rate limit"},
		{"negative retries", overrides{maxRetries: ptr(-1)}, "retries"},
		{"negative backoff", overrides{retryBackoff: ptr(-time.Second)}, "backoff"},
		{"sender ID explicitly set to empty", overrides{senderID: ptr("")}, "sender"},
	}
	for _, tc := range rejected {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newDispatcher(tc.o)

			t.Run("returns an error", func(t *testing.T) {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
			})
			t.Run("says which setting is wrong", func(t *testing.T) {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				if !strings.Contains(strings.ToLower(err.Error()), tc.mention) {
					t.Errorf("expected the error to mention %q, got %q", tc.mention, err.Error())
				}
			})
		})
	}

	t.Run("nothing set still gets every default", func(t *testing.T) {
		got, err := newDispatcher(overrides{})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("retries 3 times", func(t *testing.T) {
			if got.maxRetries != 3 {
				t.Errorf("expected 3, got %d", got.maxRetries)
			}
		})
		t.Run("waits 2 seconds between retries", func(t *testing.T) {
			if got.retryBackoff != 2*time.Second {
				t.Errorf("expected 2s, got %v", got.retryBackoff)
			}
		})
		t.Run("sends at most 10 messages per second", func(t *testing.T) {
			if got.rateLimitPerSec != 10 {
				t.Errorf("expected 10, got %d", got.rateLimitPerSec)
			}
		})
		t.Run("sends as ACME", func(t *testing.T) {
			if got.senderID != "ACME" {
				t.Errorf("expected %q, got %q", "ACME", got.senderID)
			}
		})
	})

	t.Run("sender ID left out still falls back to SMS_SENDER_ID", func(t *testing.T) {
		t.Setenv("SMS_SENDER_ID", "ACME-ALERTS")
		got, err := newDispatcher(overrides{})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("sends as the environment's sender ID", func(t *testing.T) {
			if got.senderID != "ACME-ALERTS" {
				t.Errorf("expected %q, got %q", "ACME-ALERTS", got.senderID)
			}
		})
	})

	t.Run("every setting given is kept as-is", func(t *testing.T) {
		got, err := newDispatcher(overrides{
			maxRetries:      ptr(5),
			retryBackoff:    ptr(500 * time.Millisecond),
			rateLimitPerSec: ptr(50),
			senderID:        ptr("ACME-VERIFY"),
		})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("keeps the retry count", func(t *testing.T) {
			if got.maxRetries != 5 {
				t.Errorf("expected 5, got %d", got.maxRetries)
			}
		})
		t.Run("keeps the backoff", func(t *testing.T) {
			if got.retryBackoff != 500*time.Millisecond {
				t.Errorf("expected 500ms, got %v", got.retryBackoff)
			}
		})
		t.Run("keeps the rate limit", func(t *testing.T) {
			if got.rateLimitPerSec != 50 {
				t.Errorf("expected 50, got %d", got.rateLimitPerSec)
			}
		})
		t.Run("keeps the sender ID", func(t *testing.T) {
			if got.senderID != "ACME-VERIFY" {
				t.Errorf("expected %q, got %q", "ACME-VERIFY", got.senderID)
			}
		})
	})
}
