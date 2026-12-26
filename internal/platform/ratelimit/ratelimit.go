// Package ratelimit đếm sự kiện theo cửa sổ thời gian trong bộ nhớ (một instance).
package ratelimit

import (
	"sync"
	"time"
)

type window struct {
	count int
	ends  time.Time
}

// Limiter đếm theo khóa. Giá trị zero không dùng được; gọi New.
type Limiter struct {
	mu        sync.Mutex
	windows   map[string]window
	nextSweep time.Time
	now       func() time.Time
}

// New tạo Limiter.
func New() *Limiter {
	return &Limiter{windows: map[string]window{}, now: time.Now}
}

// Hit tăng bộ đếm và trả số lần trong cửa sổ hiện tại.
func (l *Limiter) Hit(key string, size time.Duration) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	w := l.windows[key]
	if !now.Before(w.ends) {
		w = window{ends: now.Add(size)}
	}
	w.count++
	l.windows[key] = w
	return w.count
}

// Count trả bộ đếm hiện tại mà không tăng.
func (l *Limiter) Count(key string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.windows[key]
	if !l.now().Before(w.ends) {
		return 0
	}
	return w.count
}

// Reset xóa bộ đếm.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.windows, key)
}

func (l *Limiter) sweep(now time.Time) {
	if now.Before(l.nextSweep) {
		return
	}
	for k, w := range l.windows {
		if !now.Before(w.ends) {
			delete(l.windows, k)
		}
	}
	l.nextSweep = now.Add(time.Minute)
}
