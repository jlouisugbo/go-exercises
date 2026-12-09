package triage

import (
	"strings"
	"testing"
)

// recordedEvent is what the tests use to inspect what your observability
// seam captured for one call to TriageTicket, independent of whatever
// concrete type you introduce for it in your own refactor.
type recordedEvent struct {
	TicketID    string
	Severity    string // normalized: trimmed and lowercased
	Priority    string
	Team        string
	Tier        string
	Escalated   bool
	NeedsReview bool
	Err         error
}

// triageTicket is expected to change as you refactor — update it to match
// your new API.
func triageTicket(t *testing.T, ticket Ticket) (Decision, error) {
	t.Helper()
	return TriageTicket(ticket)
}

// callTriageWithRecorder is expected to change as you refactor — update it
// to match your new API. It must run TriageTicket (or whatever you rename
// it to) with exactly one recorder/observer attached, and report every
// event that recorder captured for this one call, in the order they were
// produced — including an event for a call that returns an error.
func callTriageWithRecorder(t *testing.T, ticket Ticket) (Decision, error, []recordedEvent) {
	t.Helper()
	panic("update this helper once your refactor exposes a way to inject a recorder/observer and inspect what it captured")
}

// callTriageWithTwoRecorders is expected to change as you refactor — update
// it to match your new API. It must run TriageTicket with two independent
// recorders/observers attached to the same call and report how many events
// each one captured, so the tests can confirm every attached consumer sees
// every decision.
func callTriageWithTwoRecorders(t *testing.T, ticket Ticket) (countA, countB int) {
	t.Helper()
	panic("update this helper once your refactor exposes a way to attach more than one recorder/observer")
}

// callTriageRecovering is built on callTriageWithRecorder above — update
// that one helper and this one should keep working. It recovers any panic
// from the call so a test can assert that bad input no longer crashes the
// process.
func callTriageRecovering(t *testing.T, ticket Ticket) (panicked bool, decision Decision, err error, events []recordedEvent) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			panicked = true
		}
	}()
	decision, err, events = callTriageWithRecorder(t, ticket)
	return
}

// End of helpers — the tests below should not need to change as you refactor. But you are welcome to change them if you find you need to!

func TestTriageTicket(t *testing.T) {
	t.Run("low severity with no keywords", func(t *testing.T) {
		got, err := triageTicket(t, Ticket{ID: "t1", ReportedSeverity: "low", Body: "How do I export my data?"})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("sets priority P3", func(t *testing.T) {
			if got.Priority != "P3" {
				t.Errorf("expected P3, got %q", got.Priority)
			}
		})
		t.Run("assigns the general team", func(t *testing.T) {
			if got.Team != "general" {
				t.Errorf("expected general, got %q", got.Team)
			}
		})
	})

	t.Run("medium severity with no keywords", func(t *testing.T) {
		got, _ := triageTicket(t, Ticket{ID: "t2", ReportedSeverity: "medium", Body: "The export button is grayed out."})

		t.Run("sets priority P2", func(t *testing.T) {
			if got.Priority != "P2" {
				t.Errorf("expected P2, got %q", got.Priority)
			}
		})
	})

	t.Run("high severity with no keywords", func(t *testing.T) {
		got, _ := triageTicket(t, Ticket{ID: "t3", ReportedSeverity: "high", Body: "Search results look wrong."})

		t.Run("sets priority P1", func(t *testing.T) {
			if got.Priority != "P1" {
				t.Errorf("expected P1, got %q", got.Priority)
			}
		})
	})

	t.Run("critical severity with no keywords", func(t *testing.T) {
		got, _ := triageTicket(t, Ticket{ID: "t4", ReportedSeverity: "critical", Body: "Dashboard shows a blank page."})

		t.Run("sets priority P0", func(t *testing.T) {
			if got.Priority != "P0" {
				t.Errorf("expected P0, got %q", got.Priority)
			}
		})
		t.Run("assigns the general team", func(t *testing.T) {
			if got.Team != "general" {
				t.Errorf("expected general, got %q", got.Team)
			}
		})
	})

	t.Run("billing keywords route to the billing team", func(t *testing.T) {
		got, _ := triageTicket(t, Ticket{ID: "t5", ReportedSeverity: "medium", Body: "I was double charged on my last invoice."})

		t.Run("assigns the billing team", func(t *testing.T) {
			if got.Team != "billing" {
				t.Errorf("expected billing, got %q", got.Team)
			}
		})
		t.Run("priority is unaffected", func(t *testing.T) {
			if got.Priority != "P2" {
				t.Errorf("expected P2, got %q", got.Priority)
			}
		})
	})

	t.Run("outage keywords bump a non-P0 priority to P1", func(t *testing.T) {
		got, _ := triageTicket(t, Ticket{ID: "t6", ReportedSeverity: "medium", Body: "The customer dashboard is down for everyone."})

		t.Run("bumps priority to P1", func(t *testing.T) {
			if got.Priority != "P1" {
				t.Errorf("expected P1, got %q", got.Priority)
			}
		})
		t.Run("assigns the infra team", func(t *testing.T) {
			if got.Team != "infra" {
				t.Errorf("expected infra, got %q", got.Team)
			}
		})
	})

	t.Run("outage keywords on an already-critical ticket leave priority alone", func(t *testing.T) {
		got, _ := triageTicket(t, Ticket{ID: "t7", ReportedSeverity: "critical", Body: "Production is down, nobody can log in."})

		t.Run("priority stays P0", func(t *testing.T) {
			if got.Priority != "P0" {
				t.Errorf("expected P0, got %q", got.Priority)
			}
		})
		t.Run("assigns the infra team", func(t *testing.T) {
			if got.Team != "infra" {
				t.Errorf("expected infra, got %q", got.Team)
			}
		})
	})

	t.Run("enterprise tier escalates a P2 or P3 ticket to P1", func(t *testing.T) {
		got, _ := triageTicket(t, Ticket{ID: "t8", ReportedSeverity: "low", CustomerTier: "enterprise", Body: "Can we get a usage report?"})

		t.Run("escalates priority to P1", func(t *testing.T) {
			if got.Priority != "P1" {
				t.Errorf("expected P1, got %q", got.Priority)
			}
		})
	})

	t.Run("enterprise tier leaves an already P1-or-better priority alone", func(t *testing.T) {
		got, _ := triageTicket(t, Ticket{ID: "t9", ReportedSeverity: "high", CustomerTier: "enterprise", Body: "Reports are loading slowly."})

		t.Run("priority stays P1", func(t *testing.T) {
			if got.Priority != "P1" {
				t.Errorf("expected P1, got %q", got.Priority)
			}
		})
	})

	t.Run("a customer with many open tickets still gets a normal decision", func(t *testing.T) {
		got, err := triageTicket(t, Ticket{ID: "t10", ReportedSeverity: "medium", OpenTicketsForCustomer: 7, Body: "Where is my export?"})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("priority is unaffected", func(t *testing.T) {
			if got.Priority != "P2" {
				t.Errorf("expected P2, got %q", got.Priority)
			}
		})
	})

	// This test pins today's behavior for an unrecognized severity. It is
	// expected to change once that becomes a returned error instead of a
	// panic — see TestBreakingPoint.
	t.Run("unknown severity panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected a panic for an unrecognized severity")
			}
		}()
		triageTicket(t, Ticket{ID: "t11", ReportedSeverity: "nonsense"})
	})
}

// TestBreakingPoint is the README's Breaking Point written down as tests.
// Finish your refactor first, then delete the t.Skip line and make these pass.
func TestBreakingPoint(t *testing.T) {
	t.Skip("Remove this line once your refactor is done, then make the change described in the README's Breaking Point.")

	t.Run("a blocker ticket is always P0 and infra", func(t *testing.T) {
		decision, err, events := callTriageWithRecorder(t, Ticket{ID: "b1", ReportedSeverity: "blocker", Body: "please help with my invoice"})

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("sets priority P0", func(t *testing.T) {
			if decision.Priority != "P0" {
				t.Errorf("expected P0, got %q", decision.Priority)
			}
		})
		t.Run("assigns the infra team even though the body mentions billing", func(t *testing.T) {
			if decision.Team != "infra" {
				t.Errorf("expected infra, got %q", decision.Team)
			}
		})
		t.Run("records exactly one event", func(t *testing.T) {
			if len(events) != 1 {
				t.Fatalf("expected 1 event, got %d", len(events))
			}
		})
		t.Run("marks the event as escalated", func(t *testing.T) {
			if len(events) != 1 || !events[0].Escalated {
				t.Errorf("expected the event to be escalated")
			}
		})
		t.Run("the event carries the customer's tier", func(t *testing.T) {
			if len(events) != 1 || events[0].Tier != "" {
				t.Errorf("expected an empty tier, got %q", events[0].Tier)
			}
		})
	})

	t.Run("a blocker ticket is recognized regardless of case and surrounding whitespace", func(t *testing.T) {
		decision, _, events := callTriageWithRecorder(t, Ticket{ID: "b2", ReportedSeverity: "  BlockeR  "})

		t.Run("sets priority P0", func(t *testing.T) {
			if decision.Priority != "P0" {
				t.Errorf("expected P0, got %q", decision.Priority)
			}
		})
		t.Run("records the severity normalized to lowercase and trimmed", func(t *testing.T) {
			if len(events) != 1 || events[0].Severity != "blocker" {
				t.Errorf("expected severity %q, got %v", "blocker", events)
			}
		})
	})

	t.Run("a blocker ticket for an enterprise customer is still just P0, not double-escalated", func(t *testing.T) {
		decision, _, events := callTriageWithRecorder(t, Ticket{ID: "b3", ReportedSeverity: "blocker", CustomerTier: "enterprise"})

		t.Run("priority stays P0", func(t *testing.T) {
			if decision.Priority != "P0" {
				t.Errorf("expected P0, got %q", decision.Priority)
			}
		})
		t.Run("records exactly one event", func(t *testing.T) {
			if len(events) != 1 {
				t.Errorf("expected 1 event, got %d", len(events))
			}
		})
		t.Run("marks the event as escalated", func(t *testing.T) {
			if len(events) != 1 || !events[0].Escalated {
				t.Errorf("expected the event to be escalated")
			}
		})
		t.Run("the event carries the customer's tier", func(t *testing.T) {
			if len(events) != 1 || events[0].Tier != "enterprise" {
				t.Errorf("expected tier %q, got %q", "enterprise", events[0].Tier)
			}
		})
	})

	t.Run("an unrecognized severity no longer panics", func(t *testing.T) {
		panicked, _, err, events := callTriageRecovering(t, Ticket{ID: "b4", ReportedSeverity: "nonsense"})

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
		t.Run("the error mentions the unrecognized value", func(t *testing.T) {
			if err == nil || !strings.Contains(err.Error(), "nonsense") {
				t.Errorf("expected the error to mention %q, got %v", "nonsense", err)
			}
		})
		t.Run("still records one event for the failed ticket", func(t *testing.T) {
			if len(events) != 1 {
				t.Fatalf("expected 1 event, got %d", len(events))
			}
		})
		t.Run("that event carries the error", func(t *testing.T) {
			if len(events) != 1 || events[0].Err == nil {
				t.Errorf("expected the recorded event to carry the error")
			}
		})
	})

	t.Run("a customer at exactly the review threshold is flagged", func(t *testing.T) {
		_, _, events := callTriageWithRecorder(t, Ticket{ID: "b5", ReportedSeverity: "low", OpenTicketsForCustomer: 5})

		t.Run("records the ticket as needing review", func(t *testing.T) {
			if len(events) != 1 || !events[0].NeedsReview {
				t.Errorf("expected NeedsReview to be true at the threshold")
			}
		})
	})

	t.Run("a customer one ticket short of the threshold is not flagged", func(t *testing.T) {
		_, _, events := callTriageWithRecorder(t, Ticket{ID: "b6", ReportedSeverity: "low", OpenTicketsForCustomer: 4})

		t.Run("does not flag the ticket for review", func(t *testing.T) {
			if len(events) != 1 || events[0].NeedsReview {
				t.Errorf("expected NeedsReview to be false below the threshold")
			}
		})
	})

	t.Run("every attached recorder sees every decision", func(t *testing.T) {
		countA, countB := callTriageWithTwoRecorders(t, Ticket{ID: "b7", ReportedSeverity: "medium"})

		t.Run("the first recorder sees exactly one event", func(t *testing.T) {
			if countA != 1 {
				t.Errorf("expected 1, got %d", countA)
			}
		})
		t.Run("the second recorder sees exactly one event", func(t *testing.T) {
			if countB != 1 {
				t.Errorf("expected 1, got %d", countB)
			}
		})
	})

	regression := []struct {
		name      string
		ticket    Ticket
		priority  string
		team      string
		escalated bool
	}{
		{"critical severity with no keywords", Ticket{ID: "r1", ReportedSeverity: "critical", Body: "Dashboard shows a blank page."}, "P0", "general", false},
		{"billing keywords route to the billing team", Ticket{ID: "r2", ReportedSeverity: "medium", Body: "I was double charged on my last invoice."}, "P2", "billing", false},
		{"outage keywords bump a non-P0 priority to P1", Ticket{ID: "r3", ReportedSeverity: "medium", Body: "The customer dashboard is down for everyone."}, "P1", "infra", false},
		{"enterprise tier escalates a P2/P3 ticket to P1", Ticket{ID: "r4", ReportedSeverity: "low", CustomerTier: "enterprise"}, "P1", "general", true},
	}
	for _, tc := range regression {
		t.Run(tc.name, func(t *testing.T) {
			decision, err, events := callTriageWithRecorder(t, tc.ticket)

			t.Run("returns no error", func(t *testing.T) {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
			})
			t.Run("sets the expected priority", func(t *testing.T) {
				if decision.Priority != tc.priority {
					t.Errorf("expected %s, got %q", tc.priority, decision.Priority)
				}
			})
			t.Run("assigns the expected team", func(t *testing.T) {
				if decision.Team != tc.team {
					t.Errorf("expected %s, got %q", tc.team, decision.Team)
				}
			})
			t.Run("records exactly one event", func(t *testing.T) {
				if len(events) != 1 {
					t.Errorf("expected 1 event, got %d", len(events))
				}
			})
			t.Run("escalated flag matches", func(t *testing.T) {
				if len(events) != 1 || events[0].Escalated != tc.escalated {
					t.Errorf("expected escalated=%v", tc.escalated)
				}
			})
			t.Run("the recorded event agrees with the decision", func(t *testing.T) {
				if len(events) != 1 || events[0].Priority != decision.Priority || events[0].Team != decision.Team {
					t.Errorf("expected the recorded event's priority/team to match the returned decision")
				}
			})
		})
	}
}
