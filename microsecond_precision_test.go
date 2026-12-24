package clock_test

import (
	"testing"
	"time"

	"github.com/faustbrian/go-clock"
)

type nanosecondClock struct{ now time.Time }

func (c nanosecondClock) Now() time.Time { return c.now }

func TestMicrosecondPrecisionRoundsDownToWholeMicroseconds(t *testing.T) {
	zone := time.FixedZone("offset", 2*60*60)
	for _, tc := range []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{"sub-microsecond digits", time.Date(2026, 12, 24, 10, 0, 0, 123456789, zone), time.Date(2026, 12, 24, 10, 0, 0, 123456000, zone)},
		{"just below the next microsecond", time.Date(2026, 12, 24, 10, 0, 0, 999, time.UTC), time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)},
		{"already whole microseconds", time.Date(2026, 12, 24, 10, 0, 0, 5000, time.UTC), time.Date(2026, 12, 24, 10, 0, 0, 5000, time.UTC)},
		{"before the Unix epoch", time.Date(1960, 1, 1, 0, 0, 0, 1, time.UTC), time.Date(1960, 1, 1, 0, 0, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := clock.MicrosecondPrecision{Clock: nanosecondClock{tc.in}}.Now()
			if !got.Equal(tc.want) || got.Nanosecond()%1000 != 0 {
				t.Fatalf("Now() = %v, want %v", got, tc.want)
			}
			if got.Location() != tc.in.Location() {
				t.Fatalf("Now() location = %v, want %v", got.Location(), tc.in.Location())
			}
		})
	}
}

func TestMicrosecondPrecisionOverSystemHasNoMonotonicReading(t *testing.T) {
	now := clock.MicrosecondPrecision{Clock: clock.System{}}.Now()
	if now.Nanosecond()%1000 != 0 {
		t.Fatalf("Now() = %v carries sub-microsecond digits", now)
	}
	// A time without a monotonic reading compares and formats as its wall
	// time; Round(0) strips the reading, so it must already be absent.
	if now != now.Round(0) {
		t.Fatal("Now() kept a monotonic reading")
	}
}

func TestMicrosecondPrecisionPanicsOnNilClock(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Now() on a nil Clock did not panic")
		}
	}()
	//glippy:ignore nil-flow -- the test asserts the documented panic on a nil Clock
	clock.MicrosecondPrecision{}.Now()
}
