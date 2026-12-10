package http

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestLoginRateLimiter_WhenLoginAttemptsAreWithinLimit_ThenRequestsAreAllowed(t *testing.T) {
	limiter := newLoginRateLimiter(musicianLoginBurst)
	ip := "192.0.2.1"

	for attempt := 1; attempt <= musicianLoginBurst; attempt++ {
		if !limiter.tryConsumeToken(ip) {
			t.Fatalf("login attempt %d was unexpectedly denied", attempt)
		}
	}
}

func TestLoginRateLimiter_WhenLoginAttemptLimitIsExceeded_ThenReturnsTooManyRequests(t *testing.T) {
	limiter := newLoginRateLimiter(adminLoginBurst)

	loginHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	handler := limiter.middleware(loginHandler)

	sendLoginRequest := func() int {
		request := httptest.NewRequest(http.MethodPost, "/unused", nil)
		request.RemoteAddr = "192.0.2.1:12345"

		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)

		return recorder.Code
	}

	for attempt := 1; attempt <= adminLoginBurst; attempt++ {
		status := sendLoginRequest()

		if status != http.StatusNoContent {
			t.Fatalf("expected status %d, got %d",
				http.StatusNoContent, status)
		}
	}

	status := sendLoginRequest()

	if status != http.StatusTooManyRequests {
		t.Errorf("expected status %d, got %d",
			http.StatusTooManyRequests, status)
	}
}

func TestLoginRateLimiter_WhenTimePasses_ThenTokensAreRefilled(t *testing.T) {
	testTokenRefill := func(t *testing.T) {
		limiter := newLoginRateLimiter(adminLoginBurst)
		ip := "192.0.2.1"

		for attempt := 1; attempt <= adminLoginBurst; attempt++ {
			if !limiter.tryConsumeToken(ip) {
				t.Fatalf("login attempt %d was unexpectedly denied", attempt)
			}
		}

		if limiter.tryConsumeToken(ip) {
			t.Fatal("login attempt was allowed before token refill")
		}

		time.Sleep(tokenRefillInterval)

		if !limiter.tryConsumeToken(ip) {
			t.Error("login attempt was denied after token refill")
		}

		if limiter.tryConsumeToken(ip) {
			t.Error("more than one token was refilled")
		}
	}

	synctest.Test(t, testTokenRefill)
}

func TestLoginRateLimiter_WhenRequestIsDenied_ThenNoAdditionalTokensAreConsumed(t *testing.T) {
	testDeniedLoginAttempt := func(t *testing.T) {
		limiter := newLoginRateLimiter(adminLoginBurst)
		ip := "192.0.2.1"

		for attempt := 1; attempt <= adminLoginBurst; attempt++ {
			if !limiter.tryConsumeToken(ip) {
				t.Fatalf("login attempt %d was unexpectedly denied", attempt)
			}
		}

		halfRefillInterval := tokenRefillInterval / 2

		time.Sleep(halfRefillInterval)

		if limiter.tryConsumeToken(ip) {
			t.Fatal("login attempt was unexpectedly allowed")
		}

		time.Sleep(halfRefillInterval)

		if !limiter.tryConsumeToken(ip) {
			t.Error("denied login attempt prevented token refill")
		}
	}

	synctest.Test(t, testDeniedLoginAttempt)
}

func TestLoginRateLimiter_WhenRequestsHaveDifferentIPAddresses_ThenRateLimitsAreIndependent(t *testing.T) {
	limiter := newLoginRateLimiter(1)

	firstIP := "192.0.2.1"
	secondIP := "192.0.2.2"

	if !limiter.tryConsumeToken(firstIP) {
		t.Fatal("first client was unexpectedly denied")
	}

	if limiter.tryConsumeToken(firstIP) {
		t.Fatal("first client exceeded login attempt limit")
	}

	if !limiter.tryConsumeToken(secondIP) {
		t.Error("second client was affected by first client's rate limit")
	}
}

func TestLoginRateLimiter_WhenRequestsTargetDifferentRoles_ThenRateLimitsAreIndependent(t *testing.T) {
	adminLimiter := newLoginRateLimiter(adminLoginBurst)
	musicianLimiter := newLoginRateLimiter(musicianLoginBurst)

	ip := "192.0.2.1"

	for attempt := 1; attempt <= adminLoginBurst; attempt++ {
		if !adminLimiter.tryConsumeToken(ip) {
			t.Fatalf("admin login attempt %d was unexpectedly denied", attempt)
		}
	}

	if adminLimiter.tryConsumeToken(ip) {
		t.Fatal("admin login attempt was allowed after reaching limit")
	}

	if !musicianLimiter.tryConsumeToken(ip) {
		t.Error("musician login was affected by admin rate limit")
	}
}

func TestLoginRateLimiter_WhenClientTokensAreFullyRefilled_ThenClientIsRemoved(t *testing.T) {
	testClientCleanup := func(t *testing.T) {
		limiter := newLoginRateLimiter(adminLoginBurst)

		inactiveIP := "192.0.2.1"
		activeIP := "192.0.2.2"
		newIP := "192.0.2.3"

		if !limiter.tryConsumeToken(inactiveIP) {
			t.Fatal("first client was unexpectedly denied")
		}

		time.Sleep(tokenRefillInterval / 2)

		if !limiter.tryConsumeToken(activeIP) {
			t.Fatal("second client was unexpectedly denied")
		}

		time.Sleep(tokenRefillInterval / 2)

		if !limiter.tryConsumeToken(newIP) {
			t.Fatal("new client was unexpectedly denied")
		}

		if _, exists := limiter.clients[inactiveIP]; exists {
			t.Error("inactive client was not removed")
		}

		if _, exists := limiter.clients[activeIP]; !exists {
			t.Error("active client was incorrectly removed")
		}
	}

	synctest.Test(t, testClientCleanup)
}

func TestLoginRateLimiter_WhenClientLimitIsReached_ThenClientCountDoesNotExceedLimit(t *testing.T) {
	limiter := newLoginRateLimiter(adminLoginBurst)

	for clientIndex := 0; clientIndex < maxTrackedClients; clientIndex++ {
		ip := fmt.Sprintf("10.0.%d.%d", clientIndex/256, clientIndex%256)

		if !limiter.tryConsumeToken(ip) {
			t.Fatalf("client %s was unexpectedly denied", ip)
		}
	}

	newIP := "192.0.2.1"

	if limiter.tryConsumeToken(newIP) {
		t.Error("new client was allowed after reaching client limit")
	}

	existingIP := "10.0.0.0"

	if !limiter.tryConsumeToken(existingIP) {
		t.Error("existing client was incorrectly denied")
	}

	clientCount := len(limiter.clients)

	if clientCount != maxTrackedClients {
		t.Errorf("expected %d clients, got %d",
			maxTrackedClients, clientCount)
	}
}
