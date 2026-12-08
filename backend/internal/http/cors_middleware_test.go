package http

import (
	"net/http"
	"strings"
	"testing"
)

func TestCORSMiddleware_WhenOriginIsAllowed_ThenReturnsCORSHeadersWithCredentials(t *testing.T) {
	allowedOrigin := "http://localhost:5173"
	handler := newTestCORSMiddleware(allowedOrigin)

	request := newRequestWithOrigin(http.MethodGet, allowedOrigin)
	response := sendTestRequest(t, handler, request)

	assertResponseStatus(t, response, http.StatusOK)
	assertResponseHeader(t, response, "Access-Control-Allow-Origin", allowedOrigin)
	assertResponseHeader(t, response, "Access-Control-Allow-Credentials", "true")
}

func TestCORSMiddleware_WhenOriginIsNotAllowed_ThenDoesNotReturnAccessControlAllowOrigin(t *testing.T) {
	handler := newTestCORSMiddleware("http://localhost:5173")

	request := newRequestWithOrigin(http.MethodGet, "https://untrusted.example.org")
	response := sendTestRequest(t, handler, request)

	assertResponseStatus(t, response, http.StatusOK)
	assertResponseHeader(t, response, "Access-Control-Allow-Origin", "")
	assertResponseHeader(t, response, "Access-Control-Allow-Credentials", "")
}

func TestCORSMiddleware_WhenPreflightRequestIsAllowed_ThenReturnsPreflightHeaders(t *testing.T) {
	allowedOrigin := "http://localhost:5173"
	handler := newTestCORSMiddleware(allowedOrigin)

	request := newRequestWithOrigin(http.MethodOptions, allowedOrigin)
	request.Header.Set("Access-Control-Request-Method", http.MethodPost)
	request.Header.Set("Access-Control-Request-Headers", "Content-Type")

	response := sendTestRequest(t, handler, request)

	expectedAllowedMethods := "GET, POST, PUT, PATCH, DELETE, OPTIONS"
	expectedAllowedHeaders := "Content-Type, Authorization"

	assertResponseStatus(t, response, http.StatusNoContent)
	assertResponseHeader(t, response, "Access-Control-Allow-Origin", allowedOrigin)
	assertResponseHeader(t, response, "Access-Control-Allow-Credentials", "true")
	assertResponseHeader(t, response, "Access-Control-Allow-Methods", expectedAllowedMethods)
	assertResponseHeader(t, response, "Access-Control-Allow-Headers", expectedAllowedHeaders)
}

func TestCORSMiddleware_WhenMultipleOriginsAreConfigured_ThenEachConfiguredOriginIsAllowed(t *testing.T) {
	allowedOrigins := []string{
		"http://localhost:5173",
		"https://frontend.example.org",
	}

	handler := newTestCORSMiddleware(
		strings.Join(allowedOrigins, ", "),
	)

	for _, origin := range allowedOrigins {
		t.Run(origin, func(t *testing.T) {
			request := newRequestWithOrigin(http.MethodGet, origin)
			response := sendTestRequest(t, handler, request)

			assertResponseStatus(t, response, http.StatusOK)
			assertResponseHeader(t, response, "Access-Control-Allow-Origin", origin)
		})
	}
}

// Test setup

func newTestCORSMiddleware(allowedOrigins string) http.Handler {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	return CORSMiddleware(allowedOrigins, nextHandler)
}

func assertResponseHeader(
	t *testing.T,
	response *http.Response,
	headerName string,
	expectedValue string,
) {
	t.Helper()

	actualValue := response.Header.Get(headerName)

	if actualValue != expectedValue {
		t.Errorf("expected header %q to have value %q, got %q",
			headerName, expectedValue, actualValue)
	}
}
