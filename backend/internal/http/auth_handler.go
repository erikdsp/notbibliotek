package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/erikdsp/notbibliotek/backend/internal/auth"

	"github.com/alexedwards/scs/v2"
)

const (
	sessionRoleKey = "role"
	musicianRole   = "musician"
	adminRole      = "admin"
)

type AuthHandler struct {
	sessions             auth.SessionManagers
	musicianPasswordHash string
	adminPasswordHash    string
}

func NewAuthHandler(
	sessions auth.SessionManagers,
	musicianPasswordHash string,
	adminPasswordHash string,
) *AuthHandler {
	return &AuthHandler{
		sessions:             sessions,
		musicianPasswordHash: musicianPasswordHash,
		adminPasswordHash:    adminPasswordHash,
	}
}

func (h *AuthHandler) LoginMusician(w http.ResponseWriter, r *http.Request) {
	h.login(w, r, h.sessions.Musician, h.musicianPasswordHash, musicianRole)
}

func (h *AuthHandler) LoginAdmin(w http.ResponseWriter, r *http.Request) {
	h.login(w, r, h.sessions.Admin, h.adminPasswordHash, adminRole)
}

func (h *AuthHandler) LogoutMusician(w http.ResponseWriter, r *http.Request) {
	h.logout(w, r, h.sessions.Musician, musicianRole)
}

func (h *AuthHandler) LogoutAdmin(w http.ResponseWriter, r *http.Request) {
	h.logout(w, r, h.sessions.Admin, adminRole)
}

func (h *AuthHandler) login(
	w http.ResponseWriter,
	r *http.Request,
	sessionManager *scs.SessionManager,
	passwordHash string,
	role string,
) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)

	var request LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if request.Password == "" {
		writeError(w, "password is required", http.StatusBadRequest)
		return
	}

	match, err := auth.VerifyPassword(request.Password, passwordHash)
	if err != nil {
		log.Printf("failed to verify password: %v", err)
		writeError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if !match {
		writeError(w, "invalid password", http.StatusUnauthorized)
		return
	}

	if err := sessionManager.RenewToken(r.Context()); err != nil {
		log.Printf("failed to renew session token: %v", err)
		writeError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	sessionManager.Put(r.Context(), sessionRoleKey, role)

	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) logout(
	w http.ResponseWriter,
	r *http.Request,
	sessionManager *scs.SessionManager,
	role string,
) {
	ctx := r.Context()

	if sessionManager.GetString(ctx, sessionRoleKey) == role {
		if err := sessionManager.Destroy(ctx); err != nil {
			log.Printf("failed to destroy session: %v", err)
			writeError(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func checkSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
