package main

import (
	"sync"
	"time"
)

type clientState struct {
	tokens     float64
	lastRefill time.Time
}

type RateLimiter struct {
	mu              sync.Mutex
	clients         map[string]*clientState
	refillRate      float64
	capacity        float64
	now             func() time.Time
	lastCleanup     time.Time
	cleanupInterval time.Duration
	clientTTL       time.Duration
}

func NewRateLimiter(refillRate float64, capacity float64) *RateLimiter {
	return &RateLimiter{
		clients:         make(map[string]*clientState),
		refillRate:      refillRate,
		capacity:        capacity,
		now:             time.Now,
		lastCleanup:     time.Now(),
		cleanupInterval: time.Minute,
		clientTTL:       10 * time.Minute,
	}
}

func (r *RateLimiter) Allow(ip string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	now := r.now()
	r.cleanupLocked(now)
	
	state, exists := r.clients[ip]
	if !exists {
		r.clients[ip] = &clientState{
			tokens:     r.capacity - 1,
			lastRefill: now,
		}
		return true
	}
	
	elapsed := now.Sub(state.lastRefill)
	state.tokens += elapsed.Seconds() * r.refillRate
	if state.tokens > r.capacity {
		state.tokens = r.capacity
	}
	
	state.lastRefill = now
	
	if state.tokens >= 1 {
		state.tokens--
		return true
	}
	
	return false
}

func (r *RateLimiter) cleanupLocked(now time.Time) {
	if now.Sub(r.lastCleanup) < r.cleanupInterval {
		return
	}
	
	cutoff := now.Add(-r.clientTTL)
	for ip, state := range r.clients {
		if state.lastRefill.Before(cutoff) {
			delete(r.clients, ip)
		}
	}
	
	r.lastCleanup = now
}
