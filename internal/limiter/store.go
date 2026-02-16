package limiter

import (
	"sync"

	"github.com/rateguard/rateguard/internal/config"
)

// Store holds limiters for global, per-IP, and per-key scopes. Thread-safe.
type Store struct {
	global Limiter
	perIP  Limiter
	perKey Limiter
	mu     sync.RWMutex
}

// NewStore builds limiters from config. LimiterType must be "token_bucket" or "sliding_window".
func NewStore(cfg *config.LimitsConfig, limiterType string) *Store {
	mk := func(r *config.LimitRule) Limiter {
		if r == nil {
			return nil
		}
		rps := r.RequestsPerSecond
		if rps <= 0 {
			rps = float64(cfg.Defaults.RequestsPerSecond)
		}
		burst := r.Burst
		if burst <= 0 {
			burst = cfg.Defaults.Burst
		}
		if limiterType == "sliding_window" {
			return NewSlidingWindow(rps, burst)
		}
		return NewTokenBucket(rps, burst)
	}
	return &Store{
		global: mk(cfg.Global),
		perIP:  mk(cfg.PerIP),
		perKey: mk(cfg.PerKey),
	}
}

// Allow returns true if the request is allowed for the given keys. All applicable
// limiters (global, perIP, perKey) must allow.
func (s *Store) Allow(globalKey, ipKey, apiKey string) bool {
	s.mu.RLock()
	global, perIP, perKey := s.global, s.perIP, s.perKey
	s.mu.RUnlock()
	if global != nil && !global.Allow(globalKey) {
		return false
	}
	if perIP != nil && !perIP.Allow(ipKey) {
		return false
	}
	if perKey != nil && apiKey != "" && !perKey.Allow(apiKey) {
		return false
	}
	return true
}

// Reconfigure replaces limiters with new ones from cfg. Used for hot reload.
func (s *Store) Reconfigure(cfg *config.LimitsConfig, limiterType string) {
	newStore := NewStore(cfg, limiterType)
	s.mu.Lock()
	s.global = newStore.global
	s.perIP = newStore.perIP
	s.perKey = newStore.perKey
	s.mu.Unlock()
}
