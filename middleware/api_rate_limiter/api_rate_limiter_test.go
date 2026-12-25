package api_rate_limiter

import (
	"sync"
	"testing"

	"golang.org/x/time/rate"
)

func TestRateLimiterBasic(t *testing.T) {
	arl := NewAPIRateLimiter()
	if err := arl.Init(nil, Option(func(o *LimiterOption) {
		o.rateLimit = 1
		o.burst = 1
	})); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if !arl.LimitCheck("a") {
		t.Fatal("first request should pass")
	}
	if arl.LimitCheck("a") {
		t.Fatal("second immediate request should be limited")
	}
	if !arl.LimitCheck("b") {
		t.Fatal("different api should have its own limiter")
	}
}

func TestRateLimiterConcurrentSameLimiter(t *testing.T) {
	arl := NewAPIRateLimiter()
	if err := arl.Init(nil, func(o *LimiterOption) { o.rateLimit = 1000; o.burst = 100 }); err != nil {
		t.Fatalf("Init: %v", err)
	}
	first := arl.GetLimiter("same")
	var wg sync.WaitGroup
	results := make([]*rate.Limiter, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = arl.GetLimiter("same")
			arl.LimitCheck("same")
		}(i)
	}
	wg.Wait()
	for i, l := range results {
		if l != first {
			t.Fatalf("limiter %d is not the same instance", i)
		}
	}
}
