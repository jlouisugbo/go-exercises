package maintenance

import (
	"strings"
	"testing"
	"time"
)

// scheduleService is expected to change as you refactor — update it to
// match your new API.
func scheduleService(equipmentType string, lastServiced time.Time) (time.Time, error) {
	return ScheduleNextService(equipmentType, lastServiced)
}

// tryScheduleService calls scheduleService but reports a panic instead of
// crashing the whole test run. It's built on scheduleService, so it
// shouldn't need its own update.
func tryScheduleService(equipmentType string, lastServiced time.Time) (got time.Time, panicked any, err error) {
	defer func() { panicked = recover() }()
	got, err = scheduleService(equipmentType, lastServiced)
	return got, panicked, err
}

// End of helpers — the tests below should not need to change as you refactor. But you are welcome to change them if you find you need to!

func TestScheduleNextService(t *testing.T) {
	lastServiced := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("empty equipment type", func(t *testing.T) {
		_, err := scheduleService("", lastServiced)

		t.Run("returns an error", func(t *testing.T) {
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	})

	t.Run("tractor", func(t *testing.T) {
		got, err := scheduleService("tractor", lastServiced)

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("shortens the interval to 80 days", func(t *testing.T) {
			want := lastServiced.AddDate(0, 0, 80)
			if !got.Equal(want) {
				t.Errorf("expected %v, got %v", want, got)
			}
		})
	})

	t.Run("harvester", func(t *testing.T) {
		got, err := scheduleService("harvester", lastServiced)

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("shortens the interval to 70 days", func(t *testing.T) {
			want := lastServiced.AddDate(0, 0, 70)
			if !got.Equal(want) {
				t.Errorf("expected %v, got %v", want, got)
			}
		})
	})

	t.Run("irrigation_pump", func(t *testing.T) {
		got, err := scheduleService("irrigation_pump", lastServiced)

		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("lengthens the interval to 105 days", func(t *testing.T) {
			want := lastServiced.AddDate(0, 0, 105)
			if !got.Equal(want) {
				t.Errorf("expected %v, got %v", want, got)
			}
		})
	})

	t.Run("unrecognized equipment type", func(t *testing.T) {
		// The current implementation has no case for an equipment type it
		// doesn't recognize, so the lookup returns a nil strategy and the
		// call below panics. This test is expected to change once you
		// refactor: TestBreakingPoint below describes what should happen
		// instead.
		t.Run("panics instead of returning an error", func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Fatal("expected a panic for an unrecognized equipment type, got none")
				}
			}()
			_, _ = scheduleService("forklift", lastServiced)
		})
	})
}

// TestBreakingPoint is the README's Breaking Point written down as tests.
// Finish your refactor first, then delete the t.Skip line and make these pass.
func TestBreakingPoint(t *testing.T) {
	t.Skip("Remove this line once your refactor is done, then make the change described in the README's Breaking Point.")

	lastServiced := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("drone", func(t *testing.T) {
		got, panicked, err := tryScheduleService("drone", lastServiced)

		t.Run("does not panic", func(t *testing.T) {
			if panicked != nil {
				t.Fatalf("expected no panic, got %v", panicked)
			}
		})
		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("lengthens the interval to 120 days", func(t *testing.T) {
			want := lastServiced.AddDate(0, 0, 120)
			if !got.Equal(want) {
				t.Errorf("expected %v, got %v", want, got)
			}
		})
	})

	t.Run("equipment type typed with different capitalization", func(t *testing.T) {
		got, panicked, err := tryScheduleService("Tractor", lastServiced)

		t.Run("does not panic", func(t *testing.T) {
			if panicked != nil {
				t.Fatalf("expected no panic, got %v", panicked)
			}
		})
		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("is scheduled like a tractor", func(t *testing.T) {
			want := lastServiced.AddDate(0, 0, 80)
			if !got.Equal(want) {
				t.Errorf("expected %v, got %v", want, got)
			}
		})
	})

	t.Run("drone typed in capitals", func(t *testing.T) {
		got, panicked, err := tryScheduleService("DRONE", lastServiced)

		t.Run("does not panic", func(t *testing.T) {
			if panicked != nil {
				t.Fatalf("expected no panic, got %v", panicked)
			}
		})
		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("is scheduled like a drone", func(t *testing.T) {
			want := lastServiced.AddDate(0, 0, 120)
			if !got.Equal(want) {
				t.Errorf("expected %v, got %v", want, got)
			}
		})
	})

	t.Run("equipment type typed with surrounding whitespace", func(t *testing.T) {
		got, panicked, err := tryScheduleService("  irrigation_pump\n", lastServiced)

		t.Run("does not panic", func(t *testing.T) {
			if panicked != nil {
				t.Fatalf("expected no panic, got %v", panicked)
			}
		})
		t.Run("returns no error", func(t *testing.T) {
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
		t.Run("is scheduled like an irrigation pump", func(t *testing.T) {
			want := lastServiced.AddDate(0, 0, 105)
			if !got.Equal(want) {
				t.Errorf("expected %v, got %v", want, got)
			}
		})
	})

	t.Run("unrecognized equipment type", func(t *testing.T) {
		_, panicked, err := tryScheduleService("tracter", lastServiced)

		t.Run("does not panic", func(t *testing.T) {
			if panicked != nil {
				t.Fatalf("expected no panic, got %v", panicked)
			}
		})
		t.Run("returns an error", func(t *testing.T) {
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
		t.Run("names the unrecognized type in the error", func(t *testing.T) {
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), "tracter") {
				t.Errorf("expected the error to mention %q, got %q", "tracter", err.Error())
			}
		})
	})

	t.Run("whitespace-only equipment type", func(t *testing.T) {
		_, panicked, err := tryScheduleService("   ", lastServiced)

		t.Run("does not panic", func(t *testing.T) {
			if panicked != nil {
				t.Fatalf("expected no panic, got %v", panicked)
			}
		})
		t.Run("returns an error", func(t *testing.T) {
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	})

	t.Run("existing equipment types keep their intervals", func(t *testing.T) {
		cases := []struct {
			equipmentType string
			days          int
		}{
			{"tractor", 80},
			{"harvester", 70},
			{"irrigation_pump", 105},
		}
		for _, tc := range cases {
			t.Run(tc.equipmentType, func(t *testing.T) {
				got, panicked, err := tryScheduleService(tc.equipmentType, lastServiced)
				if panicked != nil || err != nil {
					t.Fatalf("expected a schedule, got panic %v / error %v", panicked, err)
				}
				want := lastServiced.AddDate(0, 0, tc.days)
				if !got.Equal(want) {
					t.Errorf("expected %v, got %v", want, got)
				}
			})
		}
	})
}
