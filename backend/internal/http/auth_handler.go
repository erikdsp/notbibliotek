package http

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/erikdsp/notbibliotek/backend/internal/auth"

	"github.com/alexedwards/scs/v2"
)

const (
	sessionRoleKey                   = "role"
	musicianRole                     = "musician"
	adminRole                        = "admin"
	maxLoginRequestSize        int64 = 4 * 1024
	maxConcurrentVerifications       = 2
	maxPendingVerifications          = 32
	verificationWaitTimeout          = 5 * time.Second
)

var errVerificationLimitReached = errors.New("verification limit reached")

type AuthHandler struct {
	sessions             auth.SessionManagers
	musicianPasswordHash string
	adminPasswordHash    string
	verificationSlots    chan struct{}
	pendingVerifications chan struct{}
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
		verificationSlots:    make(chan struct{}, maxConcurrentVerifications),
		pendingVerifications: make(chan struct{}, maxPendingVerifications),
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
	r.Body = http.MaxBytesReader(w, r.Body, maxLoginRequestSize)

	var request LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if request.Password == "" {
		writeError(w, "password is required", http.StatusBadRequest)
		return
	}

	match, err := h.verifyPasswordWithLimit(
		r.Context(),
		request.Password,
		passwordHash,
	)

	if r.Context().Err() != nil {
		return
	}

	if errors.Is(err, errVerificationLimitReached) {
		writeError(w, "too many login requests", http.StatusTooManyRequests)
		return
	}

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

func (h *AuthHandler) verifyPasswordWithLimit(
	ctx context.Context,
	password string,
	passwordHash string,
) (bool, error) {
	select {
	case h.pendingVerifications <- struct{}{}:
		defer releaseSlot(h.pendingVerifications)
	default:
		return false, errVerificationLimitReached
	}

	timer := time.NewTimer(verificationWaitTimeout)
	defer timer.Stop()

	select {
	case h.verificationSlots <- struct{}{}:
		defer releaseSlot(h.verificationSlots)
	case <-timer.C:
		return false, errVerificationLimitReached
	case <-ctx.Done():
		return false, ctx.Err()
	}

	if ctx.Err() != nil {
		return false, ctx.Err()
	}

	return auth.VerifyPassword(password, passwordHash)
}

func releaseSlot(slots chan struct{}) {
	<-slots
}
