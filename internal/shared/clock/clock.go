package clock

import "time"

// Clock provides an abstraction for time operations
// This allows for easy testing and time manipulation
type Clock interface {
	Now() time.Time
	Since(t time.Time) time.Duration
}

// RealClock implements Clock using the system clock
type RealClock struct{}

// NewRealClock creates a new RealClock instance
func NewRealClock() Clock {
	return &RealClock{}
}

// Now returns the current time
func (r *RealClock) Now() time.Time {
	return time.Now()
}

// Since returns the time elapsed since t
func (r *RealClock) Since(t time.Time) time.Duration {
	return time.Since(t)
}
