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
	limiter := newLoginRateLimiter(musicianLoginBurst, "")
	ip := "192.0.2.1"

	for attempt := 1; attempt <= musicianLoginBurst; attempt++ {
		if !limiter.tryConsumeToken(ip) {
			t.Fatalf("login attempt %d was unexpectedly denied", attempt)
		}
	}
}

func TestLoginRateLimiter_WhenLoginAttemptLimitIsExceeded_ThenReturnsTooManyRequests(t *testing.T) {
	limiter := newLoginRateLimiter(adminLoginBurst, "")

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
		limiter := newLoginRateLimiter(adminLoginBurst, "")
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
		limiter := newLoginRateLimiter(adminLoginBurst, "")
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
	limiter := newLoginRateLimiter(1, "")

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
	adminLimiter := newLoginRateLimiter(adminLoginBurst, "")
	musicianLimiter := newLoginRateLimiter(musicianLoginBurst, "")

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
		limiter := newLoginRateLimiter(adminLoginBurst, "")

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
	limiter := newLoginRateLimiter(adminLoginBurst, "")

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

func TestLoginRateLimiter_ResolveClientIP(t *testing.T) {
	const trustedProxyIP = "192.0.2.10"
	const proxyRemoteAddr = "192.0.2.10:12345"
	const clientRemoteAddr = "192.0.2.1:54321"

	testCases := []struct {
		name             string
		trustedProxyHost string
		remoteAddr       string
		forwardedValues  []string
		expectedIP       string
	}{
		{
			name:       "WhenRequestIsDirect_ThenRemoteIPIsUsed",
			remoteAddr: clientRemoteAddr,
			expectedIP: "192.0.2.1",
		},
		{
			name:            "WhenNoProxyIsConfigured_ThenForwardedIPIsIgnored",
			remoteAddr:      clientRemoteAddr,
			forwardedValues: []string{"192.0.2.2"},
			expectedIP:      "192.0.2.1",
		},
		{
			name:             "WhenRequestComesFromTrustedProxy_ThenForwardedIPIsUsed",
			trustedProxyHost: trustedProxyIP,
			remoteAddr:       proxyRemoteAddr,
			forwardedValues:  []string{"192.0.2.1"},
			expectedIP:       "192.0.2.1",
		},
		{
			name:             "WhenRequestComesFromUntrustedClient_ThenForwardedIPIsIgnored",
			trustedProxyHost: trustedProxyIP,
			remoteAddr:       clientRemoteAddr,
			forwardedValues:  []string{"192.0.2.2"},
			expectedIP:       "192.0.2.1",
		},
		{
			name:             "WhenForwardedIPIsMissing_ThenRemoteIPIsUsed",
			trustedProxyHost: trustedProxyIP,
			remoteAddr:       proxyRemoteAddr,
			expectedIP:       trustedProxyIP,
		},
		{
			name:             "WhenForwardedIPIsInvalid_ThenRemoteIPIsUsed",
			trustedProxyHost: trustedProxyIP,
			remoteAddr:       proxyRemoteAddr,
			forwardedValues:  []string{"invalid-address"},
			expectedIP:       trustedProxyIP,
		},
		{
			name:             "WhenMultipleForwardedHeadersExist_ThenRemoteIPIsUsed",
			trustedProxyHost: trustedProxyIP,
			remoteAddr:       proxyRemoteAddr,
			forwardedValues:  []string{"192.0.2.1", "192.0.2.2"},
			expectedIP:       trustedProxyIP,
		},
		{
			name:             "WhenForwardedHeaderContainsMultipleIPs_ThenRemoteIPIsUsed",
			trustedProxyHost: trustedProxyIP,
			remoteAddr:       proxyRemoteAddr,
			forwardedValues:  []string{"192.0.2.1, 192.0.2.2"},
			expectedIP:       trustedProxyIP,
		},
		{
			name:             "WhenForwardedIPContainsIPv6Zone_ThenRemoteIPIsUsed",
			trustedProxyHost: trustedProxyIP,
			remoteAddr:       proxyRemoteAddr,
			forwardedValues:  []string{"fe80::1%eth0"},
			expectedIP:       trustedProxyIP,
		},
		{
			name:       "WhenRemoteIPIsIPv4MappedIPv6_ThenIPv4AddressIsUsed",
			remoteAddr: "[::ffff:192.0.2.1]:12345",
			expectedIP: "192.0.2.1",
		},
		{
			name:             "WhenForwardedIPIsIPv4MappedIPv6_ThenIPv4AddressIsUsed",
			trustedProxyHost: trustedProxyIP,
			remoteAddr:       proxyRemoteAddr,
			forwardedValues:  []string{"::ffff:192.0.2.1"},
			expectedIP:       "192.0.2.1",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			limiter := newLoginRateLimiter(1, testCase.trustedProxyHost)

			request := httptest.NewRequest(http.MethodPost, "/unused", nil)
			request.RemoteAddr = testCase.remoteAddr

			for _, forwardedValue := range testCase.forwardedValues {
				request.Header.Add("X-Forwarded-For", forwardedValue)
			}

			clientIP, err := limiter.resolveClientIP(request)
			if err != nil {
				t.Fatal(err)
			}

			if clientIP != testCase.expectedIP {
				t.Errorf("expected client IP %q, got %q",
					testCase.expectedIP, clientIP)
			}
		})
	}
}

func TestLoginRateLimiter_WhenSameIPUsesDifferentSourcePorts_ThenRateLimitIsShared(t *testing.T) {
	limiter := newLoginRateLimiter(1, "")

	loginHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	handler := limiter.middleware(loginHandler)

	firstRequest := httptest.NewRequest(http.MethodPost, "/unused", nil)
	firstRequest.RemoteAddr = "192.0.2.1:12345"

	firstRecorder := httptest.NewRecorder()
	handler.ServeHTTP(firstRecorder, firstRequest)

	if firstRecorder.Code != http.StatusNoContent {
		t.Fatalf("first login request was unexpectedly denied: %d",
			firstRecorder.Code)
	}

	secondRequest := httptest.NewRequest(http.MethodPost, "/unused", nil)
	secondRequest.RemoteAddr = "192.0.2.1:54321"

	secondRecorder := httptest.NewRecorder()
	handler.ServeHTTP(secondRecorder, secondRequest)

	if secondRecorder.Code != http.StatusTooManyRequests {
		t.Errorf("expected status %d, got %d",
			http.StatusTooManyRequests, secondRecorder.Code)
	}
}

func TestLoginRateLimiter_WhenRemoteAddressIsInvalid_ThenLoginIsAborted(t *testing.T) {
	limiter := newLoginRateLimiter(adminLoginBurst, "")

	loginHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("login handler was called despite invalid remote address")
	})

	handler := limiter.middleware(loginHandler)

	request := httptest.NewRequest(http.MethodPost, "/unused", nil)
	request.RemoteAddr = "invalid-address"

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d",
			http.StatusInternalServerError, recorder.Code)
	}
}
