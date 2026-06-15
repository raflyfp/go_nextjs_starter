package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type client struct {
	tokens   float64
	lastSeen time.Time
}

var (
	clients = make(map[string]*client)
	mu      sync.Mutex
)

func init() {
	// Cleanup routine to remove clients inactive for more than 3 minutes
	go func() {
		for {
			time.Sleep(1 * time.Minute)
			mu.Lock()
			for ip, c := range clients {
				if time.Since(c.lastSeen) > 3*time.Minute {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()
}

// RateLimit implements simple IP-based rate limiting (Token Bucket).
// Default capacity is 60 tokens, refilling at a rate of 1 token per second.
func RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		// Support proxies (Docker, Nginx, etc.)
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			ip = xff
		}

		mu.Lock()
		c, exists := clients[ip]
		if !exists {
			c = &client{
				tokens:   60, // Maximum tokens
				lastSeen: time.Now(),
			}
			clients[ip] = c
		}

		// Calculate tokens to add based on elapsed time (1 token per second)
		now := time.Now()
		elapsed := now.Sub(c.lastSeen).Seconds()
		c.tokens += elapsed * 1.0
		if c.tokens > 60 {
			c.tokens = 60
		}
		c.lastSeen = now

		if c.tokens < 1 {
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"message":"Too many requests. Please try again later."}`))
			return
		}

		c.tokens--
		mu.Unlock()

		next.ServeHTTP(w, r)
	})
}
