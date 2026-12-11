package http

import (
	"context"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strings"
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
	proxyLookupTimeout    = 1 * time.Second
)

type loginRateLimiter struct {
	mutex            sync.Mutex
	clients          map[string]*rate.Limiter
	burst            int
	nextCleanup      time.Time
	trustedProxyHost string
}

func newLoginRateLimiter(burst int, trustedProxyHost string) *loginRateLimiter {
	return &loginRateLimiter{
		clients:          make(map[string]*rate.Limiter),
		burst:            burst,
		trustedProxyHost: trustedProxyHost,
	}
}

func (l *loginRateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP, err := l.resolveClientIP(r)
		if err != nil {
			log.Printf("resolve login client IP: %v", err)
			writeError(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if !l.tryConsumeToken(clientIP) {
			writeError(w, "too many login requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (l *loginRateLimiter) resolveClientIP(r *http.Request) (string, error) {
	remoteEndpoint, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return "", err
	}

	remoteIP := remoteEndpoint.Addr().Unmap()

	forwardedIP, trusted := l.getTrustedForwardedClientIP(r, remoteIP)
	if trusted {
		return forwardedIP.String(), nil
	}

	return remoteIP.String(), nil
}

func (l *loginRateLimiter) getTrustedForwardedClientIP(
	r *http.Request,
	remoteIP netip.Addr,
) (netip.Addr, bool) {
	if l.trustedProxyHost == "" {
		return netip.Addr{}, false
	}

	forwardedIP, valid := extractForwardedClientIP(r)
	if !valid {
		return netip.Addr{}, false
	}

	if !l.isTrustedProxy(r.Context(), remoteIP) {
		return netip.Addr{}, false
	}

	return forwardedIP, true
}

func extractForwardedClientIP(r *http.Request) (netip.Addr, bool) {
	forwardedValues := r.Header.Values("X-Forwarded-For")
	if len(forwardedValues) != 1 {
		return netip.Addr{}, false
	}

	forwardedAddress := strings.TrimSpace(forwardedValues[0])

	forwardedIP, err := netip.ParseAddr(forwardedAddress)
	if err != nil {
		return netip.Addr{}, false
	}

	hasIPv6Zone := forwardedIP.Zone() != ""
	if hasIPv6Zone {
		return netip.Addr{}, false
	}

	return forwardedIP.Unmap(), true
}

func (l *loginRateLimiter) isTrustedProxy(
	ctx context.Context,
	remoteIP netip.Addr,
) bool {
	lookupContext, cancel := context.WithTimeout(ctx, proxyLookupTimeout)
	defer cancel()

	proxyIPs, err := net.DefaultResolver.LookupNetIP(
		lookupContext,
		"ip",
		l.trustedProxyHost,
	)
	if err != nil {
		return false
	}

	for _, proxyIP := range proxyIPs {
		if proxyIP.Unmap() == remoteIP {
			return true
		}
	}

	return false
}

func (l *loginRateLimiter) tryConsumeToken(ip string) bool {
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
