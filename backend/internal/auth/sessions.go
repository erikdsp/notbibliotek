package auth

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/alexedwards/scs/postgresstore"
	"github.com/alexedwards/scs/v2"
)

type SessionManagers struct {
	Library *scs.SessionManager
	Admin   *scs.SessionManager
}

func NewSessionManagers(db *sql.DB) SessionManagers {
	sessionStore := postgresstore.New(db)

	librarySessionManager := scs.New()
	librarySessionManager.Store = sessionStore
	librarySessionManager.Lifetime = 90 * 24 * time.Hour
	librarySessionManager.Cookie.Name = "library_session"
	librarySessionManager.Cookie.HttpOnly = true
	librarySessionManager.Cookie.Secure = true
	librarySessionManager.Cookie.Persist = true
	librarySessionManager.Cookie.SameSite = http.SameSiteLaxMode

	adminSessionManager := scs.New()
	adminSessionManager.Store = sessionStore
	adminSessionManager.Lifetime = 12 * time.Hour
	adminSessionManager.IdleTimeout = 2 * time.Hour
	adminSessionManager.Cookie.Name = "admin_session"
	adminSessionManager.Cookie.HttpOnly = true
	adminSessionManager.Cookie.Secure = true
	adminSessionManager.Cookie.Persist = false
	adminSessionManager.Cookie.SameSite = http.SameSiteLaxMode

	return SessionManagers{
		Library: librarySessionManager,
		Admin:   adminSessionManager,
	}
}
