package http

import (
	"io/fs"
	"net/http"

	"github.com/erikdsp/notbibliotek/backend/internal/auth"
	"github.com/erikdsp/notbibliotek/docs"
)

func NewRouter(
	songHandler *SongHandler,
	songVersionHandler *SongVersionHandler,
	fileHandler *FileHandler,
	instrumentHandler *InstrumentHandler,
	concertHandler *ConcertHandler,
	healthHandler *HealthHandler,
	authHandler *AuthHandler,
	sessions auth.SessionManagers,
	customizationDir string,
	trustedProxyHost string,
) *http.ServeMux {

	mux := http.NewServeMux()

	// openAPI specification
	mux.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, docs.Files, "openapi.yaml")
	})

	// Swagger UI
	swaggerFS, err := fs.Sub(docs.Files, "swagger-ui")
	if err != nil {
		panic(err)
	}
	mux.Handle(
		"/docs/",
		http.StripPrefix("/docs/", http.FileServer(http.FS(swaggerFS))))

	// Customization
	mux.Handle(
		"GET /customization/",
		http.StripPrefix("/customization/", http.FileServer(http.Dir(customizationDir))))

	// Rate limiting
	musicianLoginLimiter := newLoginRateLimiter(musicianLoginBurst, trustedProxyHost)
	adminLoginLimiter := newLoginRateLimiter(adminLoginBurst, trustedProxyHost)

	// Health
	mux.HandleFunc("GET /api/v1/health", healthHandler.CheckHealth)

	// Authentication
	mux.Handle("POST /api/v1/auth/musician/login",
		musicianLoginLimiter.middleware(http.HandlerFunc(authHandler.LoginMusician)))
	mux.HandleFunc("POST /api/v1/auth/musician/logout", authHandler.LogoutMusician)
	mux.Handle("GET /api/v1/auth/musician/session",
		requireMusicianAccess(sessions, http.HandlerFunc(checkSession)))

	mux.Handle("POST /api/v1/auth/admin/login",
		adminLoginLimiter.middleware(http.HandlerFunc(authHandler.LoginAdmin)))
	mux.HandleFunc("POST /api/v1/auth/admin/logout", authHandler.LogoutAdmin)
	mux.Handle("GET /api/v1/auth/admin/session",
		requireAdminAccess(sessions, http.HandlerFunc(checkSession)))

	// Songs
	mux.Handle("GET /api/v1/songs",
		requireMusicianAccess(sessions, http.HandlerFunc(songHandler.GetAll)))
	mux.Handle("POST /api/v1/songs",
		requireAdminAccess(sessions, http.HandlerFunc(songHandler.Create)))
	mux.Handle("GET /api/v1/songs/{song_id}",
		requireMusicianAccess(sessions, http.HandlerFunc(songHandler.GetByID)))
	mux.Handle("PATCH /api/v1/songs/{song_id}",
		requireAdminAccess(sessions, http.HandlerFunc(songHandler.Update)))

	// Downloads
	mux.Handle("GET /api/v1/files/{file_id}/download",
		requireMusicianAccess(sessions, http.HandlerFunc(fileHandler.GetByID)))
	mux.Handle("POST /api/v1/files/download",
		requireMusicianAccess(sessions, http.HandlerFunc(fileHandler.DownloadFiles)))
	mux.Handle("GET /api/v1/download",
		requireMusicianAccess(sessions, http.HandlerFunc(songHandler.DownloadAllSongs)))
	mux.Handle("GET /api/v1/concerts/{concert_id}/download",
		requireMusicianAccess(sessions, http.HandlerFunc(concertHandler.DownloadConcert)))
	mux.Handle("GET /api/v1/songs/{song_id}/download",
		requireMusicianAccess(sessions, http.HandlerFunc(songHandler.DownloadSong)))

	// Song Versions
	mux.Handle("POST /api/v1/songs/{song_id}/versions",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.Create)))
	mux.Handle("POST /api/v1/songs/{song_id}/versions/{version_id}/score",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.UploadScore)))
	mux.Handle("PUT /api/v1/songs/{song_id}/versions/{version_id}/score",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.UpdateScore)))
	mux.Handle("DELETE /api/v1/songs/{song_id}/versions/{version_id}/score",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.DeleteScore)))
	mux.Handle("POST /api/v1/songs/{song_id}/versions/{version_id}/parts",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.UploadPart)))
	mux.Handle("PATCH /api/v1/parts/{part_id}",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.UpdatePart)))
	mux.Handle("DELETE /api/v1/parts/{part_id}",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.DeletePart)))
	mux.Handle("GET /api/v1/songs/{song_id}/versions/{version_id}/instruments",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.GetPartInstruments)))
	mux.Handle("POST /api/v1/songs/{song_id}/versions/{version_id}/duplicate",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.DuplicateSongVersion)))
	mux.Handle("POST /api/v1/songs/{song_id}/versions/{version_id}/publish",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.Publish)))

	// Part Instrument Connections
	mux.Handle("POST /api/v1/parts/{part_id}/instruments/{instrument_id}",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.CreatePartInstrumentConnection)))
	mux.Handle("DELETE /api/v1/parts/{part_id}/instruments/{instrument_id}",
		requireAdminAccess(sessions, http.HandlerFunc(songVersionHandler.DeletePartInstrumentConnection)))

	// Instruments
	mux.Handle("GET /api/v1/instruments",
		requireMusicianAccess(sessions, http.HandlerFunc(instrumentHandler.GetAll)))
	mux.Handle("POST /api/v1/instruments",
		requireAdminAccess(sessions, http.HandlerFunc(instrumentHandler.Create)))
	mux.Handle("PATCH /api/v1/instruments/{instrument_id}",
		requireAdminAccess(sessions, http.HandlerFunc(instrumentHandler.Update)))
	mux.Handle("DELETE /api/v1/instruments/{instrument_id}",
		requireAdminAccess(sessions, http.HandlerFunc(instrumentHandler.Delete)))

	// Concerts
	mux.Handle("GET /api/v1/concerts",
		requireMusicianAccess(sessions, http.HandlerFunc(concertHandler.GetAll)))
	mux.Handle("POST /api/v1/concerts",
		requireAdminAccess(sessions, http.HandlerFunc(concertHandler.Create)))
	mux.Handle("GET /api/v1/concerts/{concert_id}",
		requireMusicianAccess(sessions, http.HandlerFunc(concertHandler.GetByID)))
	mux.Handle("PATCH /api/v1/concerts/{concert_id}",
		requireAdminAccess(sessions, http.HandlerFunc(concertHandler.Update)))
	mux.Handle("DELETE /api/v1/concerts/{concert_id}",
		requireAdminAccess(sessions, http.HandlerFunc(concertHandler.Delete)))
	mux.Handle("POST /api/v1/concerts/{concert_id}/songs/{song_id}",
		requireAdminAccess(sessions, http.HandlerFunc(concertHandler.CreateConcertSongConnection)))
	mux.Handle("DELETE /api/v1/concerts/{concert_id}/songs/{song_id}",
		requireAdminAccess(sessions, http.HandlerFunc(concertHandler.DeleteConcertSongConnection)))

	return mux
}
