package auth

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/alexedwards/scs/postgresstore"
	"github.com/alexedwards/scs/v2"
)

type SessionManagers struct {
	Musician *scs.SessionManager
	Admin    *scs.SessionManager
}

func NewSessionManagers(db *sql.DB, cookieSecure bool) SessionManagers {
	musicianSessionManager := scs.New()
	musicianSessionManager.Store = postgresstore.NewWithConfig(db, postgresstore.Config{
		TableName:       "musician_sessions",
		CleanUpInterval: 5 * time.Minute,
	})
	musicianSessionManager.Lifetime = 90 * 24 * time.Hour
	musicianSessionManager.Cookie.Name = "musician_session"
	musicianSessionManager.Cookie.HttpOnly = true
	musicianSessionManager.Cookie.Secure = cookieSecure
	musicianSessionManager.Cookie.Persist = true
	musicianSessionManager.Cookie.SameSite = http.SameSiteLaxMode

	adminSessionManager := scs.New()
	adminSessionManager.Store = postgresstore.NewWithConfig(db, postgresstore.Config{
		TableName:       "admin_sessions",
		CleanUpInterval: 5 * time.Minute,
	})
	adminSessionManager.Lifetime = 12 * time.Hour
	adminSessionManager.IdleTimeout = 2 * time.Hour
	adminSessionManager.Cookie.Name = "admin_session"
	adminSessionManager.Cookie.HttpOnly = true
	adminSessionManager.Cookie.Secure = cookieSecure
	adminSessionManager.Cookie.Persist = false
	adminSessionManager.Cookie.SameSite = http.SameSiteLaxMode

	return SessionManagers{
		Musician: musicianSessionManager,
		Admin:    adminSessionManager,
	}
}
