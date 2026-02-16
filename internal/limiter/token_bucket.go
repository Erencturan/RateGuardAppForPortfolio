package limiter

import (
	"sync"
	"time"
)

// TokenBucket implements a classic token bucket: refill at rate RPS, cap at burst.
type TokenBucket struct {
	rate   float64       // tokens per second
	burst  int           // max tokens
	buckets map[string]*bucket
	mu     sync.RWMutex
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewTokenBucket returns a token-bucket limiter with the given RPS and burst.
func NewTokenBucket(rps float64, burst int) *TokenBucket {
	if burst <= 0 {
		burst = 1
	}
	return &TokenBucket{
		rate:    rps,
		burst:   burst,
		buckets: make(map[string]*bucket),
	}
}

// Allow returns true if one token can be consumed for key.
func (tb *TokenBucket) Allow(key string) bool {
	return tb.AllowN(key, 1)
}

// AllowN returns true if n tokens can be consumed for key; if true, consumes them.
func (tb *TokenBucket) AllowN(key string, n int) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	now := time.Now()
	b, ok := tb.buckets[key]
	if !ok {
		b = &bucket{tokens: float64(tb.burst), last: now}
		tb.buckets[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens += elapsed * tb.rate
	if b.tokens > float64(tb.burst) {
		b.tokens = float64(tb.burst)
	}
	b.last = now
	if b.tokens >= float64(n) {
		b.tokens -= float64(n)
		return true
	}
	return false
}
