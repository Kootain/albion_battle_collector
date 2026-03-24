package util

import (
	"context"
	"golang.org/x/time/rate"
)

// RateLimiter is a simple interface for rate limiting.
type RateLimiter interface {
	// Wait blocks until a token is available or the context is canceled.
	Wait(ctx context.Context) error
}

type tokenBucketLimiter struct {
	limiter *rate.Limiter
}

// NewRateLimiter creates a new rate limiter that allows events up to rate r and permits
// bursts of at most b tokens.
// r is the number of events per second.
func NewRateLimiter(r float64, b int) RateLimiter {
	return &tokenBucketLimiter{
		limiter: rate.NewLimiter(rate.Limit(r), b),
	}
}

func (l *tokenBucketLimiter) Wait(ctx context.Context) error {
	return l.limiter.Wait(ctx)
}
