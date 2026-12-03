package http

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	maxTrackedClients     = 10000
	cleanupInterval       = 1 * time.Minute
	tokenRefillInterval   = 1 * time.Minute
	tokensPerLoginAttempt = 1
	musicianLoginBurst    = 30
	adminLoginBurst       = 5
)

type loginRateLimiter struct {
	mutex       sync.Mutex
	clients     map[string]*rate.Limiter
	burst       int
	nextCleanup time.Time
}

func newLoginRateLimiter(burst int) *loginRateLimiter {
	return &loginRateLimiter{
		clients: make(map[string]*rate.Limiter),
		burst:   burst,
	}
}

func (l *loginRateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		if !l.allowLoginAttempt(ip) {
			writeError(w, "too many login requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (l *loginRateLimiter) allowLoginAttempt(ip string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	now := time.Now()

	if !now.Before(l.nextCleanup) {
		l.cleanupClients(now)
	}

	limiter, exists := l.clients[ip]
	if !exists {
		if len(l.clients) >= maxTrackedClients {
			return false
		}

		limiter = rate.NewLimiter(rate.Every(tokenRefillInterval), l.burst)
		l.clients[ip] = limiter
	}

	return limiter.AllowN(now, tokensPerLoginAttempt)
}

func (l *loginRateLimiter) cleanupClients(now time.Time) {
	for ip, limiter := range l.clients {
		allAttemptsAvailable := limiter.TokensAt(now) >= float64(l.burst)

		if allAttemptsAvailable {
			delete(l.clients, ip)
		}
	}

	l.nextCleanup = now.Add(cleanupInterval)
}
