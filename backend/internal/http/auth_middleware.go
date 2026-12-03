package http

import (
	"net/http"

	"github.com/erikdsp/notbibliotek/backend/internal/auth"
)

func requireMusicianAccess(sessions auth.SessionManagers, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		isMusician := sessions.Musician.GetString(ctx, sessionRoleKey) == musicianRole
		isAdmin := sessions.Admin.GetString(ctx, sessionRoleKey) == adminRole

		if !isMusician && !isAdmin {
			writeError(w, "authentication required", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func requireAdminAccess(sessions auth.SessionManagers, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sessions.Admin.GetString(r.Context(), sessionRoleKey) != adminRole {
			writeError(w, "authentication required", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
