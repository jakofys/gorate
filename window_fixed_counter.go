package gorate

import (
	"sync"
	"sync/atomic"
	"time"
)

// garantir que FixedWindowCounter implementa RateLimiter
var _ RateLimiter = &FixedWindowCounter{}

// FixedWindowCounter is a rate limiter that uses a fixed window counter algorithm
type FixedWindowCounter struct {
	mux        sync.Mutex
	counter    atomic.Int64
	limit      int64
	windowSize time.Duration
	last       time.Time
}

// NewFixedWindowCounter creates a new FixedWindowCounter rate limiter
func NewFixedWindowCounter(limit int64, windowSize time.Duration) *FixedWindowCounter {
	return &FixedWindowCounter{
		limit:      limit,
		windowSize: windowSize,
		last:       time.Now(),
	}
}

// AcquireN acquires n tokens from the rate limiter
// if the rate limit is exceeded or the value is greater than current counter
// then it returns ErrRateLimitExceed
func (fwc *FixedWindowCounter) AcquireN(value int64) error {
	fwc.mux.Lock()
	defer fwc.mux.Unlock()
	currentTime := time.Now()
	deltaTime := currentTime.Sub(fwc.last)
	if fwc.windowSize < deltaTime {
		incrementaTimesWindow := fwc.windowSize / deltaTime
		fwc.last.Add(incrementaTimesWindow * fwc.windowSize)
		fwc.counter.Store(fwc.limit)
	}
	counter := fwc.counter.Load()
	if value > counter {
		return ErrRateLimitExceed
	}
	fwc.counter.Add(-value)
	return nil
}

// Acquire acquires a token from the rate limiter
// if the rate limit is exceeded then it returns ErrRateLimitExceed
func (fwc *FixedWindowCounter) Acquire() error {
	return fwc.AcquireN(1)
}

// ReleaseN does nothing
func (fwc *FixedWindowCounter) ReleaseN(value int64) {
}

// Release does nothing
func (fwc *FixedWindowCounter) Release() {
	fwc.ReleaseN(1)
}
