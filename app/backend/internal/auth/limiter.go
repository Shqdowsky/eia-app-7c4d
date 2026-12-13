package auth

import (
	"sync"
	"time"
)

type window struct {
	start time.Time
	count int
}

// limiter allows `max` requests per key in each period. The counts live in memory only.
type limiter struct {
	mu        sync.Mutex
	max       int
	period    time.Duration
	now       func() time.Time
	windows   map[string]window
	lastSweep time.Time
}

func newLimiter(max int, period time.Duration) *limiter {
	return &limiter{max: max, period: period, now: time.Now, windows: map[string]window{}}
}

// allow counts one request. When it is refused, retryAfter says how long until the window ends.
func (l *limiter) allow(key string) (ok bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()

	// shortcut: a fixed window lets a burst of 2×max through at the boundary; use a sliding one if that matters.
	if now.Sub(l.lastSweep) >= l.period {
		for k, w := range l.windows {
			if now.Sub(w.start) >= l.period {
				delete(l.windows, k)
			}
		}
		l.lastSweep = now
	}

	w := l.windows[key]
	if now.Sub(w.start) >= l.period {
		w = window{start: now}
	}
	if w.count >= l.max {
		return false, w.start.Add(l.period).Sub(now)
	}
	w.count++
	l.windows[key] = w
	return true, 0
}
