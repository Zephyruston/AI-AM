package auth

import (
	"sync"
	"time"
)

type loginAttempt struct {
	windowStart time.Time
	failures    int
}

type loginLimiter struct {
	mu         sync.Mutex
	entries    map[string]*loginAttempt
	limit      int
	window     time.Duration
	maxEntries int
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{entries: make(map[string]*loginAttempt), limit: 5, window: 15 * time.Minute, maxEntries: 10000}
}

func (l *loginLimiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.cleanupLocked(now)
	if len(l.entries) >= l.maxEntries {
		return false
	}
	entry := l.entries[key]
	if entry == nil || now.Sub(entry.windowStart) >= l.window {
		l.entries[key] = &loginAttempt{windowStart: now}
		return true
	}
	return entry.failures < l.limit
}

func (l *loginLimiter) Failure(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry := l.entries[key]
	if entry == nil || now.Sub(entry.windowStart) >= l.window {
		entry = &loginAttempt{windowStart: now}
		l.entries[key] = entry
	}
	entry.failures++
}

func (l *loginLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func (l *loginLimiter) cleanupLocked(now time.Time) {
	for key, entry := range l.entries {
		if now.Sub(entry.windowStart) >= l.window {
			delete(l.entries, key)
		}
	}
}
