package fakeclock

import (
	"sync"
	"time"
)

type Clock struct {
	mu  sync.RWMutex
	now time.Time
}

func New(now time.Time) *Clock {
	return &Clock{now: now.UTC()}
}

func (clock *Clock) Now() time.Time {
	clock.mu.RLock()
	defer clock.mu.RUnlock()

	return clock.now
}

func (clock *Clock) Advance(duration time.Duration) {
	clock.mu.Lock()
	defer clock.mu.Unlock()

	clock.now = clock.now.Add(duration)
}
