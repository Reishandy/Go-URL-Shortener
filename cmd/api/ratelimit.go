package main

import (
	"context"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type ipClient struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// ipLimiter tracks per-IP token buckets and evicts idle entries in the background.
type ipLimiter struct {
	mu      sync.Mutex
	clients map[string]*ipClient
	rps     rate.Limit
	burst   int
}

// newIPLimiter creates a limiter and starts a cleanup goroutine tied to ctx.
func newIPLimiter(ctx context.Context, rps float64, burst int) *ipLimiter {
	l := &ipLimiter{
		clients: make(map[string]*ipClient),
		rps:     rate.Limit(rps),
		burst:   burst,
	}

	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				l.cleanup(3 * time.Minute)
			}
		}
	}()

	return l
}

// allow reports whether a single request from ip fits within its token bucket.
func (l *ipLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	c, exists := l.clients[ip]
	if !exists {
		c = &ipClient{limiter: rate.NewLimiter(l.rps, l.burst)}
		l.clients[ip] = c
	}
	c.lastSeen = time.Now()
	return c.limiter.Allow()
}

// cleanup remuves client limiters that have been idle longer than maxAge.
func (l *ipLimiter) cleanup(maxAge time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := time.Now().Add(-maxAge)
	for ip, c := range l.clients {
		if c.lastSeen.Before(cutoff) {
			delete(l.clients, ip)
		}
	}
}

// rateLimit enforces the per-IP token bucket when rate limiting is enabled.
func (app *application) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if app.cfg.rateLimitEnabled {
			ip := contextRealIP(r)
			if !app.limiter.allow(ip) {
				app.rateLimitExceeded(w, r)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
