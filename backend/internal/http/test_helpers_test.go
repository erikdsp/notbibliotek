package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"
	"github.com/erikdsp/notbibliotek/backend/internal/auth"
)

// Test setup

func newTestSessionManagers(t *testing.T) auth.SessionManagers {
	t.Helper()

	musician := scs.New()
	admin := scs.New()

	t.Cleanup(musician.Store.(*memstore.MemStore).StopCleanup)
	t.Cleanup(admin.Store.(*memstore.MemStore).StopCleanup)

	musician.Cookie.Name = "musician_session"
	admin.Cookie.Name = "admin_session"

	return auth.SessionManagers{
		Musician: musician,
		Admin:    admin,
	}
}

func newTestSessionCookie(
	t *testing.T,
	sessionManager *scs.SessionManager,
	role string,
) *http.Cookie {
	t.Helper()

	ctx, err := sessionManager.Load(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}

	sessionManager.Put(ctx, sessionRoleKey, role)

	token, _, err := sessionManager.Commit(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return &http.Cookie{
		Name:  sessionManager.Cookie.Name,
		Value: token,
	}
}

func newRequestWithOrigin(method string, origin string) *http.Request {
	request := httptest.NewRequest(
		method,
		"https://api.example.com/unused",
		nil,
	)

	request.Header.Set("Origin", origin)

	return request
}

func sendTestRequest(
	t *testing.T,
	handler http.Handler,
	request *http.Request,
) *http.Response {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	response := recorder.Result()

	t.Cleanup(func() {
		response.Body.Close()
	})

	return response
}

func wrapWithSessionMiddleware(sessions auth.SessionManagers, handler http.Handler) http.Handler {
	return sessions.Musician.LoadAndSave(
		sessions.Admin.LoadAndSave(handler),
	)
}

func assertResponseStatus(
	t *testing.T,
	response *http.Response,
	expectedStatus int,
) {
	t.Helper()

	if response.StatusCode != expectedStatus {
		t.Fatalf("expected status %d, got %d",
			expectedStatus, response.StatusCode)
	}
}
