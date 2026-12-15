package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler_WhenDatabaseIsAvailable_ThenReturnsNoContent(t *testing.T) {
	handler := NewHealthHandler(&fakeDatabasePinger{})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)

	response := sendTestRequest(t, http.HandlerFunc(handler.CheckHealth), request)

	assertResponseStatus(t, response, http.StatusNoContent)
	assertResponseBody(t, response, nil)
}

func TestHealthHandler_WhenDatabaseIsUnavailable_ThenReturnsServiceUnavailable(t *testing.T) {
	handler := NewHealthHandler(&fakeDatabasePinger{
		err: errors.New("database unavailable"),
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)

	response := sendTestRequest(t, http.HandlerFunc(handler.CheckHealth), request)

	assertResponseStatus(t, response, http.StatusServiceUnavailable)
	assertErrorResponse(t, response, "service unavailable")

}

// Test setup

type fakeDatabasePinger struct {
	err error
}

func (f *fakeDatabasePinger) PingContext(ctx context.Context) error {
	return f.err
}

func assertResponseBody(t *testing.T, response *http.Response, expected []byte) {
	t.Helper()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body, expected) {
		t.Error("response body does not match expected content")
	}
}

func assertErrorResponse(t *testing.T, response *http.Response, expected string) {
	t.Helper()

	var body struct {
		Error string `json:"error"`
	}

	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}

	if body.Error != expected {
		t.Errorf("expected error message %q, got %q", expected, body.Error)
	}
}
