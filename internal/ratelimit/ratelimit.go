package ratelimit

import (
	"math"
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter is a token bucket keyed by IP, user, or API key.
type Limiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	rate      float64 // tokens per second
	burst     float64
	lastSweep time.Time
}

func New(perMinute float64, burst int) *Limiter {
	if perMinute <= 0 {
		perMinute = 60
	}
	if burst <= 0 {
		burst = int(perMinute)
	}
	return &Limiter{rate: perMinute / 60.0, burst: float64(burst), buckets: map[string]*bucket{}, lastSweep: time.Now()}
}

// Allow consumes one token. The second return value is a retry hint.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastSweep) > 10*time.Minute {
		for k, b := range l.buckets {
			if now.Sub(b.last) > 30*time.Minute {
				delete(l.buckets, k)
			}
		}
		l.lastSweep = now
	}
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens = math.Min(l.burst, b.tokens+elapsed*l.rate)
	b.last = now
	if b.tokens < 1 {
		wait := time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
		return false, wait
	}
	b.tokens--
	return true, 0
}

type guardEntry struct {
	failures int
	locked   time.Time
	lastFail time.Time
}

// LoginGuard locks a key after repeated failures.
type LoginGuard struct {
	mu      sync.Mutex
	entries map[string]*guardEntry
}

func NewLoginGuard() *LoginGuard {
	return &LoginGuard{entries: map[string]*guardEntry{}}
}

func (g *LoginGuard) Allowed(key string) (bool, time.Duration) {
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.entries[key]
	if !ok {
		return true, 0
	}
	if now.Before(e.locked) {
		return false, e.locked.Sub(now)
	}
	if now.Sub(e.lastFail) > 2*time.Hour {
		delete(g.entries, key)
	}
	return true, 0
}

func (g *LoginGuard) Fail(key string) {
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.entries[key]
	if !ok {
		e = &guardEntry{}
		g.entries[key] = e
	}
	e.failures++
	e.lastFail = now
	switch {
	case e.failures >= 20:
		e.locked = now.Add(24 * time.Hour)
	case e.failures >= 10:
		e.locked = now.Add(time.Hour)
	case e.failures >= 5:
		e.locked = now.Add(15 * time.Minute)
	}
	if len(g.entries) > 20000 {
		for k, item := range g.entries {
			if now.Sub(item.lastFail) > 2*time.Hour && now.After(item.locked) {
				delete(g.entries, k)
			}
		}
	}
}

func (g *LoginGuard) Reset(key string) {
	g.mu.Lock()
	delete(g.entries, key)
	g.mu.Unlock()
}
