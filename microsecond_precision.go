package clock

import "time"

// MicrosecondPrecision reads its Clock and rounds the result down to a whole
// microsecond, the precision PostgreSQL timestamp columns store. Compose it
// where clock readings are persisted and later compared: a Linux clock reads
// nanoseconds, so a stored value would otherwise no longer equal the value
// the program kept, while the same code passes on platforms whose clocks
// stop at microseconds.
//
// Rounding drops the monotonic reading, so Since on a returned time uses wall
// time; measure elapsed time with the wrapped clock instead. Clock must be
// non-nil; Now panics on a nil Clock rather than choosing one.
type MicrosecondPrecision struct {
	Clock Clock
}

var _ Clock = MicrosecondPrecision{}

// Now returns Clock.Now rounded down to a whole microsecond, in the same
// location. A reading that is already whole microseconds is unchanged.
func (m MicrosecondPrecision) Now() time.Time {
	return m.Clock.Now().Truncate(time.Microsecond)
}
