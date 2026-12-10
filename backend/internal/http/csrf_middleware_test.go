package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCSRFMiddleware_WhenRequestIsSameOrigin_ThenRequestIsAllowed(t *testing.T) {
	handler := newTestCSRFMiddleware(t, "http://localhost:5173")

	request := newRequestWithOrigin(http.MethodPost, "https://api.example.com")
	request.Header.Set("Sec-Fetch-Site", "same-origin")

	response := sendTestRequest(t, handler, request)

	assertResponseStatus(t, response, http.StatusNoContent)
}

func TestCSRFMiddleware_WhenOriginIsTrusted_ThenRequestIsAllowed(t *testing.T) {
	trustedOrigins := []string{
		"http://localhost:5173",
		"https://frontend.example.org",
	}

	handler := newTestCSRFMiddleware(
		t,
		strings.Join(trustedOrigins, ", "),
	)

	for _, origin := range trustedOrigins {
		t.Run(origin, func(t *testing.T) {
			request := newRequestWithOrigin(http.MethodPost, origin)
			request.Header.Set("Sec-Fetch-Site", "cross-site")

			response := sendTestRequest(t, handler, request)

			assertResponseStatus(t, response, http.StatusNoContent)
		})
	}
}

func TestCSRFMiddleware_WhenPostRequestHasUntrustedOrigin_ThenReturnsForbidden(t *testing.T) {
	handler := newTestCSRFMiddleware(t, "http://localhost:5173")

	request := newRequestWithOrigin(http.MethodPost, "https://untrusted.example.org")
	request.Header.Set("Sec-Fetch-Site", "cross-site")

	response := sendTestRequest(t, handler, request)

	assertResponseStatus(t, response, http.StatusForbidden)
}

func TestCSRFMiddleware_WhenGetRequestIsCrossOrigin_ThenRequestIsAllowed(t *testing.T) {
	handler := newTestCSRFMiddleware(t, "http://localhost:5173")

	request := newRequestWithOrigin(http.MethodGet, "https://untrusted.example.org")
	request.Header.Set("Sec-Fetch-Site", "cross-site")

	response := sendTestRequest(t, handler, request)

	assertResponseStatus(t, response, http.StatusNoContent)
}

func TestCSRFMiddleware_WhenPostRequestLacksOriginAndSecFetchSiteHeaders_ThenRequestIsAllowed(t *testing.T) {
	handler := newTestCSRFMiddleware(t, "http://localhost:5173")

	request := httptest.NewRequest(
		http.MethodPost,
		"https://api.example.com/unused",
		nil,
	)

	response := sendTestRequest(t, handler, request)

	assertResponseStatus(t, response, http.StatusNoContent)
}

// Test setup

func newTestCSRFMiddleware(t *testing.T, allowedOrigins string) http.Handler {
	t.Helper()

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	handler, err := CSRFMiddleware(allowedOrigins, nextHandler)
	if err != nil {
		t.Fatal(err)
	}

	return handler
}
