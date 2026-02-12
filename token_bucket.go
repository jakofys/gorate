package gorate

import (
	"sync"
	"sync/atomic"
	"time"
)

// garantee that TokenBucket implements RateLimiter
var _ RateLimiter = &TokenBucket{}

// TokenBucket is a rate limiter that uses the token bucket algorithm
type TokenBucket struct {
	mux       sync.Mutex
	burstSize atomic.Int64
	rate      time.Duration
	last      time.Time
}

// NewTokenBucket creates a new token bucket rate limiter
func NewTokenBucket(rate time.Duration) *TokenBucket {
	return &TokenBucket{
		rate: rate,
		last: time.Now(),
	}
}

// AcquireN acquires n tokens from the bucket
// If the bucket is empty or does not have enough tokens, it returns ErrRateLimitExceed
func (tb *TokenBucket) AcquireN(value int64) error {
	tb.mux.Lock()
	defer tb.mux.Unlock()
	currentTime := time.Now()
	deltaTime := currentTime.Sub(tb.last)
	nbRefill := deltaTime / tb.rate
	tb.burstSize.Add(int64(nbRefill))
	tb.last = currentTime

	currentBucket := tb.burstSize.Load()
	if value > currentBucket {
		return ErrRateLimitExceed
	}
	tb.burstSize.Store(currentBucket - value)
	return nil
}

// Acquire acquires a token from the bucket
// If the bucket is empty, it returns ErrRateLimitExceed
func (tb *TokenBucket) Acquire() error {
	return tb.AcquireN(1)
}

// ReleaseN releases n tokens to the bucket
// If the bucket is full, it does nothing
func (tb *TokenBucket) ReleaseN(value int64) {
}

// Release releases a token to the bucket
// If the bucket is full, it does nothing
func (tb *TokenBucket) Release() {
	tb.ReleaseN(1)
}
