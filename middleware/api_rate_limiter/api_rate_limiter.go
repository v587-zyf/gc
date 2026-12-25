package api_rate_limiter

import (
	"context"
	"sync"

	"golang.org/x/time/rate"
)

type APIRateLimiter struct {
	options *LimiterOption

	limiterMap sync.Map

	ctx    context.Context
	cancel context.CancelFunc
}

func NewAPIRateLimiter() *APIRateLimiter {
	return &APIRateLimiter{
		options: NewLimiterOption(),
	}
}

func (arl *APIRateLimiter) Init(ctx context.Context, opts ...any) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	arl.ctx, arl.cancel = context.WithCancel(ctx)
	for _, opt := range opts {
		switch o := opt.(type) {
		case Option:
			o(arl.options)
		case func(*LimiterOption):
			o(arl.options)
		}
	}

	return
}

func (arl *APIRateLimiter) GetLimiter(api string) *rate.Limiter {
	if limiter, ok := arl.limiterMap.Load(api); ok {
		return limiter.(*rate.Limiter)
	}
	newLimiter := rate.NewLimiter(rate.Limit(arl.options.rateLimit), arl.options.burst)
	limiter, _ := arl.limiterMap.LoadOrStore(api, newLimiter)
	return limiter.(*rate.Limiter)
}

func (arl *APIRateLimiter) LimitCheck(api string) bool {
	limiter := arl.GetLimiter(api)
	return limiter.Allow()
}
