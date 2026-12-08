package security

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.laravel.com/web"
)

type rateBucket struct {
	hits []time.Time
}

var (
	rlMu      sync.Mutex
	rlBuckets = map[string]*rateBucket{}
)

// ResetRateLimiters clears in-memory rate limit buckets (intended for tests).
func ResetRateLimiters() {
	rlMu.Lock()
	rlBuckets = map[string]*rateBucket{}
	rlMu.Unlock()
}

// RateLimit applies an in-memory sliding-window limit per client IP and bucket name.
type RateLimit struct {
	Name        string
	MaxRequests int
	Window      time.Duration
}

func clientIP(r *web.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

func (m RateLimit) Handle(r *web.Request, next web.Next) *web.Response {
	maxReq := m.MaxRequests
	if maxReq <= 0 {
		maxReq = 20
	}
	window := m.Window
	if window <= 0 {
		window = time.Minute
	}

	key := m.Name + ":" + clientIP(r)
	now := time.Now()
	cutoff := now.Add(-window)

	rlMu.Lock()
	b, ok := rlBuckets[key]
	if !ok {
		b = &rateBucket{}
		rlBuckets[key] = b
	}
	kept := b.hits[:0]
	for _, ts := range b.hits {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	b.hits = kept

	if len(b.hits) >= maxReq {
		retryAfter := int(time.Until(b.hits[0].Add(window)).Seconds())
		if retryAfter < 1 {
			retryAfter = 1
		}
		rlMu.Unlock()
		return web.JSON(map[string]any{
			"message":             "Demasiados intentos. Intenta nuevamente más tarde.",
			"retry_after_seconds": retryAfter,
		}).
			WithStatus(http.StatusTooManyRequests).
			WithHeader("Retry-After", strconv.Itoa(retryAfter)).
			WithHeader("X-RateLimit-Limit", strconv.Itoa(maxReq)).
			WithHeader("X-RateLimit-Remaining", "0")
	}

	b.hits = append(b.hits, now)
	remaining := maxReq - len(b.hits)
	rlMu.Unlock()

	resp := next(r)
	if resp != nil {
		resp = resp.
			WithHeader("X-RateLimit-Limit", strconv.Itoa(maxReq)).
			WithHeader("X-RateLimit-Remaining", strconv.Itoa(remaining))
	}
	return resp
}
