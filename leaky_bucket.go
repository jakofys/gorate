package gorate

import (
	"sync"
	"sync/atomic"
)

// garantee the LeakyBucket implements the RateLimiter interface.
var _ RateLimiter = &LeakyBucket{}

// NewLeakyBucket creates a new leaky bucket rate limiter.
type LeakyBucket struct {
	mux    sync.Mutex
	bucket atomic.Int64
	limit  int64 // the max capacity of the bucket
}

// NewLeakyBucket creates a new leaky bucket rate limiter.
func NewLeakyBucket(limit int64) *LeakyBucket {
	return &LeakyBucket{
		limit: limit,
	}
}

// AcquireN acquires n tokens from the bucket.
// If the bucket is empty or value greater than available tokens in the bucket, it will return ErrRateLimitExceed.
func (lb *LeakyBucket) AcquireN(value int64) error {
	lb.mux.Lock()
	defer lb.mux.Unlock()
	currentBucket := lb.bucket.Load()
	if currentBucket-value < 0 {
		return ErrRateLimitExceed
	}
	lb.bucket.Add(-value)
	return nil
}

// Acquire acquires one token from the bucket.
// If the bucket is empty or value greater than available tokens in the bucket, it will return ErrRateLimitExceed.
func (lb *LeakyBucket) Acquire() error {
	return lb.AcquireN(1)
}

// ReleaseN releases n tokens to the bucket.
// If the bucket is full, it will not release any tokens.
func (lb *LeakyBucket) ReleaseN(value int64) {
	currentBucket := lb.bucket.Load()
	if currentBucket+value > lb.limit {
		value = lb.limit - currentBucket
	}
	lb.bucket.Add(value)
}

// Release releases one token to the bucket.
// If the bucket is full, it will not release any tokens.
func (lb *LeakyBucket) Release() {
	lb.ReleaseN(1)
}
