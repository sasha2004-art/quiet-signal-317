package httpapi

import (
	"sync"
	"time"
)

type limiterWindow struct {
	start time.Time
	count int
}

type limiter struct {
	mu      sync.Mutex
	rps     int
	windows map[string]limiterWindow
	seen    int
}

func newLimiter(rps int) *limiter {
	if rps <= 0 {
		rps = 20
	}
	return &limiter{
		rps:     rps,
		windows: make(map[string]limiterWindow),
	}
}

func (l *limiter) allow(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	l.seen++
	if l.seen%1024 == 0 {
		for k, w := range l.windows {
			if now.Sub(w.start) > time.Minute {
				delete(l.windows, k)
			}
		}
	}

	w, ok := l.windows[key]
	if !ok || now.Sub(w.start) >= time.Second {
		l.windows[key] = limiterWindow{start: now, count: 1}
		return true
	}
	if w.count >= l.rps {
		return false
	}
	w.count++
	l.windows[key] = w
	return true
}

func (a *API) allow(pid string) bool {
	return a.limiter.allow(pid)
}
