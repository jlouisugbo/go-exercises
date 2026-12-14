package ticketgate

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// newTestGate is expected to change as you refactor — update it to match
// your new API.
func newTestGate(t *testing.T, clock func() time.Time) *GateKeeper {
	t.Helper()
	g := NewGateKeeper(3, 10*time.Second)
	g.now = clock
	return g
}

// admit is expected to change as you refactor — update it to match your
// new API.
func admit(t *testing.T, g *GateKeeper, customerID string) error {
	t.Helper()
	return g.Admit(customerID)
}

// admitRecovering is built on admit above — update that one helper and
// this one should keep working. It recovers any panic from the call so a
// test can assert that bad input no longer crashes the process.
func admitRecovering(t *testing.T, g *GateKeeper, customerID string) (err error, panicked bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			panicked = true
		}
	}()
	err = admit(t, g, customerID)
	return
}

// End of helpers — the tests below should not need to change as you refactor. But you are welcome to change them if you find you need to!

func TestAdmit(t *testing.T) {
	t.Run("first request of a fresh window", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		err := admit(t, g, "alice")

		t.Run("is admitted", func(t *testing.T) {
			if err != nil {
				t.Errorf("expected nil, got %v", err)
			}
		})
	})

	t.Run("requests up to the limit", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		for i := 0; i < 3; i++ {
			err := admit(t, g, "alice")
			t.Run(fmt.Sprintf("request %d is admitted", i+1), func(t *testing.T) {
				if err != nil {
					t.Errorf("expected nil, got %v", err)
				}
			})
		}
	})

	t.Run("a request past the limit in the same window", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		for i := 0; i < 3; i++ {
			if err := admit(t, g, "alice"); err != nil {
				t.Fatalf("setup request %d: expected nil, got %v", i+1, err)
			}
		}
		err := admit(t, g, "alice")

		t.Run("is rejected", func(t *testing.T) {
			if err == nil {
				t.Error("expected an error once the window's capacity is used up, got nil")
			}
		})
	})

	t.Run("a new window", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		for i := 0; i < 3; i++ {
			if err := admit(t, g, "alice"); err != nil {
				t.Fatalf("setup request %d: expected nil, got %v", i+1, err)
			}
		}
		if err := admit(t, g, "alice"); err == nil {
			t.Fatal("setup: expected the window to already be at capacity")
		}

		clock = clock.Add(10 * time.Second)
		err := admit(t, g, "alice")

		t.Run("resets capacity", func(t *testing.T) {
			if err != nil {
				t.Errorf("expected nil, got %v", err)
			}
		})
	})

	// This pins the gate's current behavior: capacity is shared by every
	// customer, not tracked per customer. That's expected to change once
	// admission is scoped per customer — see TestBreakingPoint.
	t.Run("a different customer, with the window already at capacity", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		for i := 0; i < 3; i++ {
			if err := admit(t, g, "alice"); err != nil {
				t.Fatalf("setup request %d: expected nil, got %v", i+1, err)
			}
		}
		err := admit(t, g, "bob")

		t.Run("is currently rejected too, because capacity is shared", func(t *testing.T) {
			if err == nil {
				t.Error("expected an error: alice's requests used up the shared window")
			}
		})
	})
}

// TestBreakingPoint is the README's Breaking Point written down as tests.
// Finish your refactor first, then delete the t.Skip line and make these pass.
func TestBreakingPoint(t *testing.T) {
	t.Skip("Remove this line once your refactor is done, then make the change described in the README's Breaking Point.")

	t.Run("a lone customer under both limits", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		err1 := admit(t, g, "carol")
		err2 := admit(t, g, "carol")

		t.Run("first request is admitted", func(t *testing.T) {
			if err1 != nil {
				t.Errorf("expected nil, got %v", err1)
			}
		})
		t.Run("second request is admitted", func(t *testing.T) {
			if err2 != nil {
				t.Errorf("expected nil, got %v", err2)
			}
		})
	})

	t.Run("a customer admitted up to their own 3-per-window limit", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		for i := 0; i < 3; i++ {
			err := admit(t, g, "dave")
			t.Run(fmt.Sprintf("request %d is admitted", i+1), func(t *testing.T) {
				if err != nil {
					t.Errorf("expected nil, got %v", err)
				}
			})
		}
	})

	t.Run("a customer's own limit blocks their 4th request in the window", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		for i := 0; i < 3; i++ {
			if err := admit(t, g, "dave"); err != nil {
				t.Fatalf("setup request %d: expected nil, got %v", i+1, err)
			}
		}
		err := admit(t, g, "dave")

		t.Run("is rejected", func(t *testing.T) {
			if err == nil {
				t.Error("expected an error, got nil")
			}
		})
		t.Run("the error says to retry after a wait", func(t *testing.T) {
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), "retry after") {
				t.Errorf("expected the error to contain %q, got %v", "retry after", err)
			}
		})
	})

	t.Run("a different customer, while the first is at their own limit", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		for i := 0; i < 3; i++ {
			if err := admit(t, g, "dave"); err != nil {
				t.Fatalf("setup request %d: expected nil, got %v", i+1, err)
			}
		}
		err := admit(t, g, "erin")

		t.Run("is admitted: dave's limit does not affect erin", func(t *testing.T) {
			if err != nil {
				t.Errorf("expected nil, got %v", err)
			}
		})
	})

	t.Run("total capacity is exactly 20 admits per window, across every customer", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		for i := 0; i < 10; i++ {
			customer := fmt.Sprintf("customer-%d", i)
			for j := 0; j < 2; j++ {
				if err := admit(t, g, customer); err != nil {
					t.Fatalf("setup admit for %s, request %d: expected nil, got %v", customer, j+1, err)
				}
			}
		}
		// 20 admits done, 10 distinct customers, each only 2 of their own 3.
		err := admit(t, g, "newcomer")

		t.Run("a 21st admit from a brand-new customer is rejected", func(t *testing.T) {
			if err == nil {
				t.Error("expected an error: total on-sale capacity is used up")
			}
		})
		t.Run("the error says to retry after a wait", func(t *testing.T) {
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), "retry after") {
				t.Errorf("expected the error to contain %q, got %v", "retry after", err)
			}
		})
	})

	t.Run("customer id is case-insensitive and trimmed, independent of other customers", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		errAlice1 := admit(t, g, "Alice")
		errBob1 := admit(t, g, "bob")
		errAlice2 := admit(t, g, " alice ")
		errBob2 := admit(t, g, "bob")
		errAlice3 := admit(t, g, "ALICE")
		errAlice4 := admit(t, g, "AlIcE")

		t.Run("Alice's 1st spelling is admitted", func(t *testing.T) {
			if errAlice1 != nil {
				t.Errorf("expected nil, got %v", errAlice1)
			}
		})
		t.Run("bob's 1st request is admitted", func(t *testing.T) {
			if errBob1 != nil {
				t.Errorf("expected nil, got %v", errBob1)
			}
		})
		t.Run("' alice ' is alice's 2nd admission, still under her limit", func(t *testing.T) {
			if errAlice2 != nil {
				t.Errorf("expected nil, got %v", errAlice2)
			}
		})
		t.Run("bob's 2nd request is admitted: alice's admissions do not count against bob", func(t *testing.T) {
			if errBob2 != nil {
				t.Errorf("expected nil, got %v", errBob2)
			}
		})
		t.Run("'ALICE' is only alice's 3rd admission, not her 5th", func(t *testing.T) {
			if errAlice3 != nil {
				t.Errorf("expected nil, got %v", errAlice3)
			}
		})
		t.Run("'AlIcE' is alice's 4th admission across all spellings: over her limit", func(t *testing.T) {
			if errAlice4 == nil {
				t.Error("expected an error, got nil")
			}
		})
	})

	t.Run("an empty customer id", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		err, panicked := admitRecovering(t, g, "")

		t.Run("does not panic", func(t *testing.T) {
			if panicked {
				t.Error("expected no panic")
			}
		})
		t.Run("returns an error", func(t *testing.T) {
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
		t.Run("the error names the problem", func(t *testing.T) {
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), "customer id") {
				t.Errorf("expected the error to contain %q, got %v", "customer id", err)
			}
		})
	})

	t.Run("a whitespace-only customer id", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		err, panicked := admitRecovering(t, g, "   ")

		t.Run("does not panic", func(t *testing.T) {
			if panicked {
				t.Error("expected no panic")
			}
		})
		t.Run("returns an error", func(t *testing.T) {
			if err == nil {
				t.Error("expected an error, got nil")
			}
		})
	})

	t.Run("a new window resets each customer's own capacity", func(t *testing.T) {
		clock := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
		g := newTestGate(t, func() time.Time { return clock })

		for i := 0; i < 3; i++ {
			if err := admit(t, g, "dave"); err != nil {
				t.Fatalf("setup request %d: expected nil, got %v", i+1, err)
			}
		}
		if err := admit(t, g, "dave"); err == nil {
			t.Fatal("setup: expected dave's window to already be at capacity")
		}

		clock = clock.Add(10 * time.Second)
		err := admit(t, g, "dave")

		t.Run("dave is admitted again", func(t *testing.T) {
			if err != nil {
				t.Errorf("expected nil, got %v", err)
			}
		})
	})
}
