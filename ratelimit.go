package moderation

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// Limiter enforces per-key request counts inside a sliding time window.
type Limiter struct {
	mu      sync.Mutex
	hits    map[string][]time.Time
	max     int
	window  time.Duration
}

func NewLimiter(max int, window time.Duration) *Limiter {
	if max <= 0 {
		max = 30
	}
	if window <= 0 {
		window = time.Minute
	}
	return &Limiter{
		hits:   make(map[string][]time.Time),
		max:    max,
		window: window,
	}
}

var ErrRateLimited = fmt.Errorf("rate limit exceeded")

// Allow reports whether key may proceed and records the attempt when allowed.
func (l *Limiter) Allow(key string) bool {
	if l == nil {
		return true
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return true
	}
	now := time.Now()
	cutoff := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	stamps := l.hits[key]
	alive := stamps[:0]
	for _, t := range stamps {
		if t.After(cutoff) {
			alive = append(alive, t)
		}
	}
	if len(alive) >= l.max {
		l.hits[key] = alive
		return false
	}
	alive = append(alive, now)
	l.hits[key] = alive
	return true
}

