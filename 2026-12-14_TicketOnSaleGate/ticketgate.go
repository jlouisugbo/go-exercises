// Package ticketgate throttles admission into the purchase pipeline during
// a concert on-sale, so a flood of requests never overwhelms the backend
// that actually reserves seats.
package ticketgate

import (
	"errors"
	"sync"
	"time"
)

// GateKeeper decides whether a purchase attempt may proceed right now.
type GateKeeper struct {
	mu          sync.Mutex
	limit       int
	window      time.Duration
	count       int
	windowStart time.Time
	now         func() time.Time
}

// NewGateKeeper returns a GateKeeper that admits at most limit requests per
// window, across the whole on-sale.
func NewGateKeeper(limit int, window time.Duration) *GateKeeper {
	return &GateKeeper{
		limit:  limit,
		window: window,
		now:    time.Now,
	}
}

// Admit decides whether customerID's purchase attempt may proceed right
// now. It returns an error once the on-sale has hit capacity for the
// current window; a successful call counts against that capacity.
func (g *GateKeeper) Admit(customerID string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := g.now()
	if g.windowStart.IsZero() || now.Sub(g.windowStart) >= g.window {
		g.windowStart = now
		g.count = 0
	}

	if g.count >= g.limit {
		return errors.New("on-sale is at capacity, try again later")
	}

	g.count++
	return nil
}
