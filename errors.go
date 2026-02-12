package gorate

import "errors"

// ErrRateLimitExceed is returned when the rate limit is exceeded.
var ErrRateLimitExceed = errors.New("ratelimit: rate limit exceeded")
