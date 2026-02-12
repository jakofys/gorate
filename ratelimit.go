package gorate

type RateLimiter interface {
	AcquireN(value int64) error
	Acquire() error
	ReleaseN(value int64)
	Release()
}
