package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/alexedwards/scs/v2"
	"github.com/erikdsp/notbibliotek/backend/internal/auth"
)

func TestAuthHandler_Login(t *testing.T) {
	for _, loginRole := range newTestAuthRoles(t) {
		t.Run(loginRole.role, func(t *testing.T) {
			type loginTestCase struct {
				name           string
				body           string
				expectedStatus int
			}

			testCases := []loginTestCase{
				{
					name:           "WhenPasswordIsCorrect_ThenSessionIsCreated",
					body:           `{"password":"` + loginRole.password + `"}`,
					expectedStatus: http.StatusNoContent,
				},
				{
					name:           "WhenPasswordIsIncorrect_ThenLoginIsDenied",
					body:           `{"password":"incorrect-password"}`,
					expectedStatus: http.StatusUnauthorized,
				},
				{
					name:           "WhenPasswordIsEmpty_ThenBadRequestIsReturned",
					body:           `{"password":""}`,
					expectedStatus: http.StatusBadRequest,
				},
				{
					name:           "WhenJSONIsInvalid_ThenBadRequestIsReturned",
					body:           `invalid json`,
					expectedStatus: http.StatusBadRequest,
				},
				{
					name:           "WhenRequestBodyExceedsSizeLimit_ThenBadRequestIsReturned",
					body:           `{"password":"` + strings.Repeat("x", int(maxLoginRequestSize)) + `"}`,
					expectedStatus: http.StatusBadRequest,
				},
			}

			switch loginRole.role {
			case musicianRole:
				testCases = append(testCases, loginTestCase{
					name:           "WhenAdminPasswordIsUsed_ThenLoginIsDenied",
					body:           `{"password":"` + testAdminPassword + `"}`,
					expectedStatus: http.StatusUnauthorized,
				})
			case adminRole:
				testCases = append(testCases, loginTestCase{
					name:           "WhenMusicianPasswordIsUsed_ThenLoginIsDenied",
					body:           `{"password":"` + testMusicianPassword + `"}`,
					expectedStatus: http.StatusUnauthorized,
				})
			}

			for _, testCase := range testCases {
				t.Run(testCase.name, func(t *testing.T) {
					response := postAuthRequest(t, loginRole.loginHandler, testCase.body)

					assertResponseStatus(t, response, testCase.expectedStatus)

					cookies := response.Cookies()

					if testCase.expectedStatus == http.StatusNoContent {
						assertLoginSession(t, loginRole.sessionManager, cookies, loginRole.role)
					} else if len(cookies) != 0 {
						t.Error("unexpected session cookie after failed login")
					}
				})
			}
		})
	}
}

func TestAuthHandler_WhenAlreadyAuthenticated_ThenLoginRenewsSessionToken(t *testing.T) {
	for _, loginRole := range newTestAuthRoles(t) {
		t.Run(loginRole.role, func(t *testing.T) {
			oldCookie := newTestSessionCookie(t, loginRole.sessionManager, loginRole.role)

			response := postAuthRequest(
				t,
				loginRole.loginHandler,
				`{"password":"`+loginRole.password+`"}`,
				oldCookie,
			)

			assertResponseStatus(t, response, http.StatusNoContent)
			newCookie := assertLoginSession(t, loginRole.sessionManager, response.Cookies(), loginRole.role)
			if newCookie.Value == oldCookie.Value {
				t.Error("session token was not renewed")
			}

			assertSessionRevoked(t, loginRole.sessionManager, oldCookie.Value)
		})
	}
}

func TestAuthHandler_LoginSessionIsolation(t *testing.T) {
	roles := newTestAuthRoles(t)

	musician := requireAuthRoleByName(t, roles, musicianRole)
	admin := requireAuthRoleByName(t, roles, adminRole)

	t.Run("WhenMusicianLogsIn_ThenAdminSessionRemainsValid", func(t *testing.T) {
		assertLoginOnlyRenewsTargetSession(t, musician, admin)
	})

	t.Run("WhenAdminLogsIn_ThenMusicianSessionRemainsValid", func(t *testing.T) {
		assertLoginOnlyRenewsTargetSession(t, admin, musician)
	})
}

func TestAuthHandler_MisplacedSessionCookie(t *testing.T) {
	roles := newTestAuthRoles(t)

	musician := requireAuthRoleByName(t, roles, musicianRole)
	admin := requireAuthRoleByName(t, roles, adminRole)

	t.Run("WhenMusicianTokenIsUsedForAdminLogin_ThenMusicianSessionRemainsValid", func(t *testing.T) {
		assertLoginWithMisplacedCookiePreservesSession(t, admin, musician)
	})

	t.Run("WhenAdminTokenIsUsedForMusicianLogin_ThenAdminSessionRemainsValid", func(t *testing.T) {
		assertLoginWithMisplacedCookiePreservesSession(t, musician, admin)
	})

	t.Run("WhenMusicianTokenIsUsedForAdminLogout_ThenMusicianSessionRemainsValid", func(t *testing.T) {
		assertLogoutWithMisplacedCookiePreservesSession(t, admin, musician)
	})

	t.Run("WhenAdminTokenIsUsedForMusicianLogout_ThenAdminSessionRemainsValid", func(t *testing.T) {
		assertLogoutWithMisplacedCookiePreservesSession(t, musician, admin)
	})
}

func TestAuthHandler_WhenAuthenticated_ThenLogoutRevokesSession(t *testing.T) {
	for _, authRole := range newTestAuthRoles(t) {
		t.Run(authRole.role, func(t *testing.T) {
			sessionCookie := newTestSessionCookie(t, authRole.sessionManager, authRole.role)

			response := postAuthRequest(t, authRole.logoutHandler, "", sessionCookie)

			assertResponseStatus(t, response, http.StatusNoContent)
			assertSessionRevoked(t, authRole.sessionManager, sessionCookie.Value)
			assertCookieDeleted(t, response.Cookies(), sessionCookie.Name)
		})
	}
}

func TestAuthHandler_WhenUnauthenticated_ThenLogoutSucceeds(t *testing.T) {
	for _, authRole := range newTestAuthRoles(t) {
		t.Run(authRole.role, func(t *testing.T) {
			response := postAuthRequest(t, authRole.logoutHandler, "")

			assertResponseStatus(t, response, http.StatusNoContent)
		})
	}
}

func TestAuthHandler_WhenSessionAlreadyRevoked_ThenLogoutSucceeds(t *testing.T) {
	for _, authRole := range newTestAuthRoles(t) {
		t.Run(authRole.role, func(t *testing.T) {
			sessionCookie := newTestSessionCookie(t, authRole.sessionManager, authRole.role)

			firstResponse := postAuthRequest(t, authRole.logoutHandler, "", sessionCookie)
			assertResponseStatus(t, firstResponse, http.StatusNoContent)

			secondResponse := postAuthRequest(t, authRole.logoutHandler, "", sessionCookie)
			assertResponseStatus(t, secondResponse, http.StatusNoContent)

			assertSessionRevoked(t, authRole.sessionManager, sessionCookie.Value)
		})
	}
}

func TestAuthHandler_LogoutSessionIsolation(t *testing.T) {
	roles := newTestAuthRoles(t)

	musician := requireAuthRoleByName(t, roles, musicianRole)
	admin := requireAuthRoleByName(t, roles, adminRole)

	t.Run("WhenMusicianLogsOut_ThenAdminSessionRemainsValid", func(t *testing.T) {
		assertLogoutOnlyRevokesTargetSession(t, musician, admin)
	})

	t.Run("WhenAdminLogsOut_ThenMusicianSessionRemainsValid", func(t *testing.T) {
		assertLogoutOnlyRevokesTargetSession(t, admin, musician)
	})
}

func TestAuthHandler_VerifyPasswordWithLimit(t *testing.T) {
	handler := newTestAuthHandler(t, newTestSessionManagers(t))

	testCases := []struct {
		name          string
		password      string
		passwordHash  string
		expectedMatch bool
		expectError   bool
	}{
		{
			name:          "WhenPasswordIsCorrect_ThenReturnsMatchAndReleasesSlots",
			password:      testMusicianPassword,
			passwordHash:  handler.musicianPasswordHash,
			expectedMatch: true,
		},
		{
			name:         "WhenPasswordIsIncorrect_ThenReturnsNoMatchAndReleasesSlots",
			password:     "incorrect-password",
			passwordHash: handler.musicianPasswordHash,
		},
		{
			name:         "WhenPasswordHashIsInvalid_ThenReturnsErrorAndReleasesSlots",
			password:     testMusicianPassword,
			passwordHash: "invalid-hash",
			expectError:  true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			match, err := handler.verifyPasswordWithLimit(
				context.Background(),
				testCase.password,
				testCase.passwordHash,
			)

			if (err != nil) != testCase.expectError {
				t.Errorf("unexpected verification error: %v", err)
			}

			if match != testCase.expectedMatch {
				t.Errorf("expected match %t, got %t",
					testCase.expectedMatch, match)
			}

			assertVerificationChannelLengths(t, handler, 0, 0)
		})
	}
}

func TestAuthHandler_WhenPendingVerificationsAreFull_ThenVerificationIsDenied(t *testing.T) {
	handler := newTestAuthHandler(t, newTestSessionManagers(t))

	for i := 0; i < maxPendingVerifications; i++ {
		handler.pendingVerifications <- struct{}{}
	}

	match, err := handler.verifyPasswordWithLimit(
		context.Background(),
		testMusicianPassword,
		handler.musicianPasswordHash,
	)

	if !errors.Is(err, errVerificationLimitReached) {
		t.Errorf("expected verification limit error, got %v", err)
	}

	if match {
		t.Error("unexpected successful verification")
	}

	assertVerificationChannelLengths(t, handler, maxPendingVerifications, 0)
}

func TestAuthHandler_WhenVerificationWaitTimesOut_ThenVerificationIsDenied(t *testing.T) {
	testVerificationTimeout := func(t *testing.T) {
		handler := newTestAuthHandler(t, newTestSessionManagers(t))

		for i := 0; i < maxConcurrentVerifications; i++ {
			handler.verificationSlots <- struct{}{}
		}

		start := time.Now()

		match, err := handler.verifyPasswordWithLimit(
			context.Background(),
			testMusicianPassword,
			handler.musicianPasswordHash,
		)

		if !errors.Is(err, errVerificationLimitReached) {
			t.Errorf("expected verification limit error, got %v", err)
		}

		if match {
			t.Error("unexpected successful verification")
		}

		if time.Since(start) < verificationWaitTimeout {
			t.Error("verification returned before wait timeout")
		}

		assertVerificationChannelLengths(t, handler, 0, maxConcurrentVerifications)
	}

	synctest.Test(t, testVerificationTimeout)
}

func TestAuthHandler_WhenVerificationLimitIsReached_ThenLoginReturnsTooManyRequests(t *testing.T) {
	sessions := newTestSessionManagers(t)
	handler := newTestAuthHandler(t, sessions)

	for i := 0; i < maxPendingVerifications; i++ {
		handler.pendingVerifications <- struct{}{}
	}

	testCases := []struct {
		role         string
		loginHandler http.HandlerFunc
		password     string
	}{
		{
			role:         musicianRole,
			loginHandler: handler.LoginMusician,
			password:     testMusicianPassword,
		},
		{
			role:         adminRole,
			loginHandler: handler.LoginAdmin,
			password:     testAdminPassword,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.role, func(t *testing.T) {
			response := postAuthRequest(
				t,
				wrapWithSessionMiddleware(sessions, testCase.loginHandler),
				`{"password":"`+testCase.password+`"}`,
			)

			assertResponseStatus(t, response, http.StatusTooManyRequests)

			if len(response.Cookies()) != 0 {
				t.Error("unexpected session cookie after denied login")
			}

			assertVerificationChannelLengths(
				t,
				handler,
				maxPendingVerifications,
				0,
			)
		})
	}
}

// Test setup

const (
	testMusicianPassword = "test-musician-password"
	testAdminPassword    = "test-admin-password"
)

type testAuthRole struct {
	role           string
	loginHandler   http.Handler
	logoutHandler  http.Handler
	sessionManager *scs.SessionManager
	password       string
}

func newTestAuthRoles(t *testing.T) []testAuthRole {
	t.Helper()

	sessions := newTestSessionManagers(t)
	authHandler := newTestAuthHandler(t, sessions)

	return []testAuthRole{
		{
			role:           musicianRole,
			loginHandler:   wrapWithSessionMiddleware(sessions, http.HandlerFunc(authHandler.LoginMusician)),
			logoutHandler:  wrapWithSessionMiddleware(sessions, http.HandlerFunc(authHandler.LogoutMusician)),
			sessionManager: sessions.Musician,
			password:       testMusicianPassword,
		},
		{
			role:           adminRole,
			loginHandler:   wrapWithSessionMiddleware(sessions, http.HandlerFunc(authHandler.LoginAdmin)),
			logoutHandler:  wrapWithSessionMiddleware(sessions, http.HandlerFunc(authHandler.LogoutAdmin)),
			sessionManager: sessions.Admin,
			password:       testAdminPassword,
		},
	}
}

func newTestAuthHandler(t *testing.T, sessions auth.SessionManagers) *AuthHandler {
	t.Helper()

	musicianHash := newTestPasswordHash(t, testMusicianPassword)
	adminHash := newTestPasswordHash(t, testAdminPassword)

	return NewAuthHandler(sessions, musicianHash, adminHash)
}

func newTestPasswordHash(t *testing.T, password string) string {
	t.Helper()

	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}

	return hash
}

func postAuthRequest(
	t *testing.T,
	handler http.Handler,
	body string,
	cookies ...*http.Cookie,
) *http.Response {
	t.Helper()

	request := httptest.NewRequest(
		http.MethodPost,
		"/unused",
		strings.NewReader(body),
	)
	request.Header.Set("Content-Type", "application/json")

	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	response := recorder.Result()
	t.Cleanup(func() {
		response.Body.Close()
	})

	return response
}

func requireAuthRoleByName(
	t *testing.T,
	roles []testAuthRole,
	role string,
) testAuthRole {
	t.Helper()

	for _, authRole := range roles {
		if authRole.role == role {
			return authRole
		}
	}

	t.Fatalf("test auth role %q not found", role)
	return testAuthRole{}
}

func assertLoginSession(
	t *testing.T,
	sessionManager *scs.SessionManager,
	cookies []*http.Cookie,
	expectedRole string,
) *http.Cookie {
	t.Helper()

	if len(cookies) != 1 {
		t.Fatalf("expected one session cookie, got %d", len(cookies))
	}

	cookie := cookies[0]

	if cookie.Name != sessionManager.Cookie.Name {
		t.Fatalf("expected cookie %q, got %q",
			sessionManager.Cookie.Name, cookie.Name)
	}

	if cookie.Value == "" {
		t.Fatal("session token is empty")
	}

	emptyContext := context.Background()
	sessionContext, err := sessionManager.Load(emptyContext, cookie.Value)
	if err != nil {
		t.Fatal(err)
	}

	role := sessionManager.GetString(sessionContext, sessionRoleKey)

	if role != expectedRole {
		t.Errorf("expected session role %q, got %q", expectedRole, role)
	}
	return cookie
}

func assertSessionRevoked(
	t *testing.T,
	sessionManager *scs.SessionManager,
	token string,
) {
	t.Helper()

	emptyContext := context.Background()
	sessionContext, err := sessionManager.Load(emptyContext, token)
	if err != nil {
		t.Fatal(err)
	}

	if sessionManager.GetString(sessionContext, sessionRoleKey) != "" {
		t.Error("revoked session still grants access")
	}
}

func assertCookieDeleted(
	t *testing.T,
	cookies []*http.Cookie,
	expectedCookieName string,
) {
	t.Helper()

	if len(cookies) != 1 {
		t.Fatalf("expected one deletion cookie, got %d", len(cookies))
	}

	cookie := cookies[0]

	if cookie.Name != expectedCookieName {
		t.Errorf("expected cookie %q, got %q",
			expectedCookieName, cookie.Name)
	}

	if cookie.MaxAge >= 0 {
		t.Error("cookie was not marked for deletion")
	}
}

func assertLoginOnlyRenewsTargetSession(
	t *testing.T,
	loginRole testAuthRole,
	preservedRole testAuthRole,
) {
	t.Helper()

	oldCookie := newTestSessionCookie(t, loginRole.sessionManager, loginRole.role)
	preservedCookie := newTestSessionCookie(t, preservedRole.sessionManager, preservedRole.role)

	response := postAuthRequest(
		t,
		loginRole.loginHandler,
		`{"password":"`+loginRole.password+`"}`,
		oldCookie,
		preservedCookie,
	)

	assertResponseStatus(t, response, http.StatusNoContent)
	assertLoginSession(t, loginRole.sessionManager, response.Cookies(), loginRole.role)
	assertSessionRevoked(t, loginRole.sessionManager, oldCookie.Value)
	assertSessionRole(t, preservedRole.sessionManager, preservedCookie.Value, preservedRole.role)
}

func assertLoginWithMisplacedCookiePreservesSession(
	t *testing.T,
	loginRole testAuthRole,
	tokenOwnerRole testAuthRole,
) {
	t.Helper()

	misplacedCookie := newMisplacedSessionCookie(
		t,
		tokenOwnerRole,
		loginRole.sessionManager.Cookie.Name,
	)

	response := postAuthRequest(
		t,
		loginRole.loginHandler,
		`{"password":"`+loginRole.password+`"}`,
		misplacedCookie,
	)

	assertResponseStatus(t, response, http.StatusNoContent)
	assertLoginSession(t, loginRole.sessionManager, response.Cookies(), loginRole.role)
	assertSessionRole(t, tokenOwnerRole.sessionManager, misplacedCookie.Value, tokenOwnerRole.role)
}

func assertLogoutWithMisplacedCookiePreservesSession(
	t *testing.T,
	logoutRole testAuthRole,
	tokenOwnerRole testAuthRole,
) {
	t.Helper()

	misplacedCookie := newMisplacedSessionCookie(
		t,
		tokenOwnerRole,
		logoutRole.sessionManager.Cookie.Name,
	)

	response := postAuthRequest(t, logoutRole.logoutHandler, "", misplacedCookie)

	assertResponseStatus(t, response, http.StatusNoContent)
	assertSessionRole(t, tokenOwnerRole.sessionManager, misplacedCookie.Value, tokenOwnerRole.role)
}

func newMisplacedSessionCookie(
	t *testing.T,
	sessionRole testAuthRole,
	wrongCookieName string,
) *http.Cookie {
	t.Helper()

	sessionCookie := newTestSessionCookie(
		t,
		sessionRole.sessionManager,
		sessionRole.role,
	)

	sessionCookie.Name = wrongCookieName

	return sessionCookie
}

func assertLogoutOnlyRevokesTargetSession(
	t *testing.T,
	logoutRole testAuthRole,
	preservedRole testAuthRole,
) {
	t.Helper()

	logoutCookie := newTestSessionCookie(t, logoutRole.sessionManager, logoutRole.role)
	preservedCookie := newTestSessionCookie(t, preservedRole.sessionManager, preservedRole.role)

	response := postAuthRequest(
		t,
		logoutRole.logoutHandler,
		"",
		logoutCookie,
		preservedCookie,
	)

	assertResponseStatus(t, response, http.StatusNoContent)
	assertCookieDeleted(t, response.Cookies(), logoutCookie.Name)
	assertSessionRevoked(t, logoutRole.sessionManager, logoutCookie.Value)
	assertSessionRole(t, preservedRole.sessionManager, preservedCookie.Value, preservedRole.role)
}

func assertSessionRole(
	t *testing.T,
	sessionManager *scs.SessionManager,
	token string,
	expectedRole string,
) {
	t.Helper()

	emptyContext := context.Background()
	sessionContext, err := sessionManager.Load(emptyContext, token)
	if err != nil {
		t.Fatal(err)
	}

	role := sessionManager.GetString(sessionContext, sessionRoleKey)

	if role != expectedRole {
		t.Errorf("expected session role %q, got %q", expectedRole, role)
	}
}

func assertVerificationChannelLengths(
	t *testing.T,
	handler *AuthHandler,
	expectedPendingVerifications int,
	expectedOccupiedSlots int,
) {
	t.Helper()

	if pendingVerifications := len(handler.pendingVerifications); pendingVerifications != expectedPendingVerifications {
		t.Errorf("expected %d pending verifications, got %d",
			expectedPendingVerifications, pendingVerifications)
	}

	if occupiedSlots := len(handler.verificationSlots); occupiedSlots != expectedOccupiedSlots {
		t.Errorf("expected %d occupied verification slots, got %d",
			expectedOccupiedSlots, occupiedSlots)
	}
}

func waitForPendingVerification(t *testing.T, handler *AuthHandler) {
	t.Helper()

	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()

	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()

	for {
		if len(handler.pendingVerifications) > 0 {
			return
		}

		select {
		case <-timer.C:
			t.Fatal("verification did not enter pending queue")
		case <-ticker.C:
		}
	}
}
