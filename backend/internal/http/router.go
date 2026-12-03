package http

import (
	"io/fs"
	"net/http"

	"github.com/erikdsp/notbibliotek/docs"
)

func NewRouter(
	songHandler *SongHandler,
	songVersionHandler *SongVersionHandler,
	fileHandler *FileHandler,
	instrumentHandler *InstrumentHandler,
	concertHandler *ConcertHandler,
	authHandler *AuthHandler,
	customizationDir string,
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

	// Authentication
	mux.HandleFunc("POST /api/v1/auth/musician/login", authHandler.LoginMusician)
	mux.HandleFunc("POST /api/v1/auth/admin/login", authHandler.LoginAdmin)

	// Songs
	mux.HandleFunc("GET /api/v1/songs", songHandler.GetAll)
	mux.HandleFunc("POST /api/v1/songs", songHandler.Create)
	mux.HandleFunc("GET /api/v1/songs/{song_id}", songHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/songs/{song_id}", songHandler.Update)

	// Downloads
	mux.HandleFunc("GET /api/v1/files/{file_id}/download", fileHandler.GetByID)
	mux.HandleFunc("POST /api/v1/files/download", fileHandler.DownloadFiles)
	mux.HandleFunc("GET /api/v1/download", songHandler.DownloadAllSongs)
	mux.HandleFunc("GET /api/v1/concerts/{concert_id}/download", concertHandler.DownloadConcert)
	mux.HandleFunc("GET /api/v1/songs/{song_id}/download", songHandler.DownloadSong)

	// Song Versions
	mux.HandleFunc("POST /api/v1/songs/{song_id}/versions", songVersionHandler.Create)
	mux.HandleFunc("POST /api/v1/songs/{song_id}/versions/{version_id}/score", songVersionHandler.UploadScore)
	mux.HandleFunc("PUT /api/v1/songs/{song_id}/versions/{version_id}/score", songVersionHandler.UpdateScore)
	mux.HandleFunc("DELETE /api/v1/songs/{song_id}/versions/{version_id}/score", songVersionHandler.DeleteScore)
	mux.HandleFunc("POST /api/v1/songs/{song_id}/versions/{version_id}/parts", songVersionHandler.UploadPart)
	mux.HandleFunc("PATCH /api/v1/parts/{part_id}", songVersionHandler.UpdatePart)
	mux.HandleFunc("DELETE /api/v1/parts/{part_id}", songVersionHandler.DeletePart)
	mux.HandleFunc("GET /api/v1/songs/{song_id}/versions/{version_id}/instruments", songVersionHandler.GetPartInstruments)
	mux.HandleFunc("POST /api/v1/songs/{song_id}/versions/{version_id}/duplicate", songVersionHandler.DuplicateSongVersion)
	mux.HandleFunc("POST /api/v1/songs/{song_id}/versions/{version_id}/publish", songVersionHandler.Publish)

	// Part Instrument Connections
	mux.HandleFunc("POST /api/v1/parts/{part_id}/instruments/{instrument_id}", songVersionHandler.CreatePartInstrumentConnection)
	mux.HandleFunc("DELETE /api/v1/parts/{part_id}/instruments/{instrument_id}", songVersionHandler.DeletePartInstrumentConnection)

	// Instruments
	mux.HandleFunc("GET /api/v1/instruments", instrumentHandler.GetAll)
	mux.HandleFunc("POST /api/v1/instruments", instrumentHandler.Create)
	mux.HandleFunc("PATCH /api/v1/instruments/{instrument_id}", instrumentHandler.Update)
	mux.HandleFunc("DELETE /api/v1/instruments/{instrument_id}", instrumentHandler.Delete)

	// Concerts
	mux.HandleFunc("GET /api/v1/concerts", concertHandler.GetAll)
	mux.HandleFunc("POST /api/v1/concerts", concertHandler.Create)
	mux.HandleFunc("GET /api/v1/concerts/{concert_id}", concertHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/concerts/{concert_id}", concertHandler.Update)
	mux.HandleFunc("DELETE /api/v1/concerts/{concert_id}", concertHandler.Delete)
	mux.HandleFunc("POST /api/v1/concerts/{concert_id}/songs/{song_id}", concertHandler.CreateConcertSongConnection)
	mux.HandleFunc("DELETE /api/v1/concerts/{concert_id}/songs/{song_id}", concertHandler.DeleteConcertSongConnection)

	return mux
}
