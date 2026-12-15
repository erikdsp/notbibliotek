package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouter_EndpointAccess(t *testing.T) {
	sessions := newTestSessionManagers(t)
	musicianCookie := newTestSessionCookie(t, sessions.Musician, musicianRole)
	trustedProxyHost := ""

	router := NewRouter(
		&SongHandler{},
		&SongVersionHandler{},
		&FileHandler{},
		&InstrumentHandler{},
		&ConcertHandler{},
		NewHealthHandler(&fakeDatabasePinger{}),
		newTestAuthHandler(t, sessions),
		sessions,
		t.TempDir(),
		trustedProxyHost,
	)

	handler := wrapWithSessionMiddleware(sessions, router)

	type protectedRoute struct {
		method string
		path   string
	}

	musicianRoutes := []protectedRoute{
		{http.MethodGet, "/api/v1/auth/musician/session"},
		{http.MethodGet, "/api/v1/songs"},
		{http.MethodGet, "/api/v1/songs/song-id"},
		{http.MethodGet, "/api/v1/files/file-id/download"},
		{http.MethodPost, "/api/v1/files/download"},
		{http.MethodGet, "/api/v1/download"},
		{http.MethodGet, "/api/v1/concerts/concert-id/download"},
		{http.MethodGet, "/api/v1/songs/song-id/download"},
		{http.MethodGet, "/api/v1/instruments"},
		{http.MethodGet, "/api/v1/concerts"},
		{http.MethodGet, "/api/v1/concerts/concert-id"},
	}

	adminRoutes := []protectedRoute{
		{http.MethodGet, "/api/v1/auth/admin/session"},
		{http.MethodPost, "/api/v1/songs"},
		{http.MethodPatch, "/api/v1/songs/song-id"},
		{http.MethodPost, "/api/v1/songs/song-id/versions"},
		{http.MethodPost, "/api/v1/songs/song-id/versions/version-id/score"},
		{http.MethodPut, "/api/v1/songs/song-id/versions/version-id/score"},
		{http.MethodDelete, "/api/v1/songs/song-id/versions/version-id/score"},
		{http.MethodPost, "/api/v1/songs/song-id/versions/version-id/parts"},
		{http.MethodPatch, "/api/v1/parts/part-id"},
		{http.MethodDelete, "/api/v1/parts/part-id"},
		{http.MethodGet, "/api/v1/songs/song-id/versions/version-id/instruments"},
		{http.MethodPost, "/api/v1/songs/song-id/versions/version-id/duplicate"},
		{http.MethodPost, "/api/v1/songs/song-id/versions/version-id/publish"},
		{http.MethodPost, "/api/v1/parts/part-id/instruments/instrument-id"},
		{http.MethodDelete, "/api/v1/parts/part-id/instruments/instrument-id"},
		{http.MethodPost, "/api/v1/instruments"},
		{http.MethodPatch, "/api/v1/instruments/instrument-id"},
		{http.MethodDelete, "/api/v1/instruments/instrument-id"},
		{http.MethodPost, "/api/v1/concerts"},
		{http.MethodPatch, "/api/v1/concerts/concert-id"},
		{http.MethodDelete, "/api/v1/concerts/concert-id"},
		{http.MethodPost, "/api/v1/concerts/concert-id/songs/song-id"},
		{http.MethodDelete, "/api/v1/concerts/concert-id/songs/song-id"},
	}

	testCases := []struct {
		name    string
		routes  []protectedRoute
		cookies []*http.Cookie
	}{
		{
			name:   "WhenUnauthenticated_ThenAllProtectedEndpointsAreDenied",
			routes: append(musicianRoutes, adminRoutes...),
		},
		{
			name:    "WhenMusicianSessionExists_ThenAdminEndpointsAreDenied",
			routes:  adminRoutes,
			cookies: []*http.Cookie{musicianCookie},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			for _, route := range testCase.routes {
				request := httptest.NewRequest(route.method, route.path, nil)

				for _, cookie := range testCase.cookies {
					request.AddCookie(cookie)
				}

				response := sendTestRequest(t, handler, request)

				if response.StatusCode != http.StatusUnauthorized {
					t.Errorf("%s %s: expected status %d, got %d",
						route.method,
						route.path,
						http.StatusUnauthorized,
						response.StatusCode,
					)
				}
			}
		})
	}
}
