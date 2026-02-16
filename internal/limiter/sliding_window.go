package limiter

import (
	"sync"
	"time"
)

// SlidingWindow implements a sliding-window rate limiter using a ring of timestamps.
type SlidingWindow struct {
	rate   float64       // max requests per second
	burst  int           // max requests in window
	windows map[string]*window
	mu     sync.RWMutex
}

type window struct {
	timestamps []time.Time
	last       int
}

// NewSlidingWindow returns a sliding-window limiter. Window ≈ burst/rate seconds.
func NewSlidingWindow(rps float64, burst int) *SlidingWindow {
	if burst <= 0 {
		burst = 1
	}
	return &SlidingWindow{
		rate:    rps,
		burst:   burst,
		windows: make(map[string]*window),
	}
}

// Allow returns true if the request is within rate for key.
func (sw *SlidingWindow) Allow(key string) bool {
	return sw.AllowN(key, 1)
}

// AllowN returns true if n requests can be allowed; if true, records them.
func (sw *SlidingWindow) AllowN(key string, n int) bool {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	now := time.Now()
	w, ok := sw.windows[key]
	if !ok {
		w = &window{timestamps: make([]time.Time, 0, sw.burst*2)}
		sw.windows[key] = w
	}
	// Drop timestamps older than 1 second (sliding window)
	cutoff := now.Add(-time.Second)
	i := 0
	for _, t := range w.timestamps {
		if t.After(cutoff) {
			w.timestamps[i] = t
			i++
		}
	}
	w.timestamps = w.timestamps[:i]
	if len(w.timestamps)+n <= sw.burst {
		for j := 0; j < n; j++ {
			w.timestamps = append(w.timestamps, now)
		}
		return true
	}
	return false
}
