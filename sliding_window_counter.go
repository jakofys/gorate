package gorate

import (
	"sync"
	"time"
)

// garantee that SlidingWindowCounter implements RateLimiter interface
var _ RateLimiter = &SlidingWindowCounter{}

// SlidingWindowCounter is a rate limiter that uses a sliding window counter to limit the number of requests.
// It is thread safe.
type SlidingWindowCounter struct {
	mux        sync.Mutex
	limit      int64
	windowSize time.Duration
	counter    []time.Time
}

// NewSlidingWindowCounter creates a new SlidingWindowCounter rate limiter.
func NewSlidingWindowCounter(limit int64, windowSize time.Duration) *SlidingWindowCounter {
	return &SlidingWindowCounter{
		limit:      limit,
		windowSize: windowSize,
		counter:    make([]time.Time, 0, limit),
	}
}

// AcquireN acquires n tokens from the rate limiter.
// If the bucket is empty or value greater than available tokens in the bucket in current window
// then it will return ErrRateLimitExceed.
func (swc *SlidingWindowCounter) AcquireN(value int64) error {
	swc.mux.Lock()
	defer swc.mux.Unlock()
	now := time.Now()
	moveIndex := 0
	for i, token := range swc.counter {
		if token.After(now.Add(-swc.windowSize)) {
			moveIndex = i
			break
		}
	}
	if moveIndex != 0 {
		copy(swc.counter[0:], swc.counter[moveIndex:])
		swc.counter = swc.counter[:moveIndex]
	}
	if int64(len(swc.counter)) > swc.limit {
		return ErrRateLimitExceed
	}
	return nil
}

// Acquire acquires a token from the rate limiter.
// If the bucket is empty in current window
// then it will return ErrRateLimitExceed.
func (swc *SlidingWindowCounter) Acquire() error {
	return swc.AcquireN(1)
}

// ReleaseN do nothing because don't need to release tokens in sliding window counter.
func (swc *SlidingWindowCounter) ReleaseN(value int64) {
}

// Release do nothing because don't need to release tokens in sliding window counter.
func (swc *SlidingWindowCounter) Release() {
	swc.ReleaseN(1)
}
