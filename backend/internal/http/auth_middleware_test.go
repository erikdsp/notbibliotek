package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthMiddleware_SessionRoleAccess(t *testing.T) {
	sessions := newTestSessionManagers(t)

	musicianCookie := newTestSessionCookie(t, sessions.Musician, musicianRole)
	adminCookie := newTestSessionCookie(t, sessions.Admin, adminRole)

	testCases := []struct {
		name                   string
		cookies                []*http.Cookie
		expectedMusicianStatus int
		expectedAdminStatus    int
	}{
		{
			name:                   "WhenUnauthenticated_ThenAllAccessIsDenied",
			expectedMusicianStatus: http.StatusUnauthorized,
			expectedAdminStatus:    http.StatusUnauthorized,
		},
		{
			name:                   "WhenMusicianSessionExists_ThenOnlyMusicianAccessIsAllowed",
			cookies:                []*http.Cookie{musicianCookie},
			expectedMusicianStatus: http.StatusNoContent,
			expectedAdminStatus:    http.StatusUnauthorized,
		},
		{
			name:                   "WhenAdminSessionExists_ThenBothAccessLevelsAreAllowed",
			cookies:                []*http.Cookie{adminCookie},
			expectedMusicianStatus: http.StatusNoContent,
			expectedAdminStatus:    http.StatusNoContent,
		},
		{
			name:                   "WhenBothSessionsExist_ThenBothAccessLevelsAreAllowed",
			cookies:                []*http.Cookie{musicianCookie, adminCookie},
			expectedMusicianStatus: http.StatusNoContent,
			expectedAdminStatus:    http.StatusNoContent,
		},
		{
			name: "WhenMusicianTokenIsUsedInAdminCookie_ThenAllAccessIsDenied",
			cookies: []*http.Cookie{
				{
					Name:  adminCookie.Name,
					Value: musicianCookie.Value,
				},
			},
			expectedMusicianStatus: http.StatusUnauthorized,
			expectedAdminStatus:    http.StatusUnauthorized,
		},
		{
			name: "WhenAdminTokenIsUsedInMusicianCookie_ThenAllAccessIsDenied",
			cookies: []*http.Cookie{
				{
					Name:  musicianCookie.Name,
					Value: adminCookie.Value,
				},
			},
			expectedMusicianStatus: http.StatusUnauthorized,
			expectedAdminStatus:    http.StatusUnauthorized,
		},
		{
			name: "WhenMusicianTokenIsInvalid_ThenAllAccessIsDenied",
			cookies: []*http.Cookie{
				{
					Name:  musicianCookie.Name,
					Value: musicianCookie.Value + "-invalid",
				},
			},
			expectedMusicianStatus: http.StatusUnauthorized,
			expectedAdminStatus:    http.StatusUnauthorized,
		},
		{
			name: "WhenAdminTokenIsInvalid_ThenAllAccessIsDenied",
			cookies: []*http.Cookie{
				{
					Name:  adminCookie.Name,
					Value: adminCookie.Value + "-invalid",
				},
			},
			expectedMusicianStatus: http.StatusUnauthorized,
			expectedAdminStatus:    http.StatusUnauthorized,
		},
	}

	next := http.HandlerFunc(checkSession)

	musicianHandler := wrapWithSessionMiddleware(
		sessions,
		requireMusicianAccess(sessions, next),
	)

	adminHandler := wrapWithSessionMiddleware(
		sessions,
		requireAdminAccess(sessions, next),
	)

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assertAccessStatus(t, musicianHandler, testCase.cookies, testCase.expectedMusicianStatus)
			assertAccessStatus(t, adminHandler, testCase.cookies, testCase.expectedAdminStatus)
		})
	}
}

// Test setup

func assertAccessStatus(
	t *testing.T,
	handler http.Handler,
	cookies []*http.Cookie,
	expectedStatus int,
) {
	t.Helper()

	request := httptest.NewRequest(http.MethodGet, "/session", nil)

	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != expectedStatus {
		t.Errorf("expected status %d, got %d",
			expectedStatus, recorder.Code)
	}
}
