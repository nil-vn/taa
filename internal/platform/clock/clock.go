// Package clock owns the injectable application time source.
package clock

import "time"

// Clock supplies the current time to application and domain services.
type Clock interface {
	Now() time.Time
}

// SystemClock reads the host clock and normalizes it to UTC.
type SystemClock struct{}

// NewSystemClock returns the production application clock.
func NewSystemClock() SystemClock {
	return SystemClock{}
}

// Now returns the current instant in UTC.
func (SystemClock) Now() time.Time {
	return time.Now().UTC()
}
