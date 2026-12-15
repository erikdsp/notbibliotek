package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/erikdsp/notbibliotek/backend/internal/application"
	"github.com/erikdsp/notbibliotek/backend/internal/auth"
	httpHandler "github.com/erikdsp/notbibliotek/backend/internal/http"

	"github.com/erikdsp/notbibliotek/backend/internal/infrastructure/localfilestorage"
	"github.com/erikdsp/notbibliotek/backend/internal/infrastructure/pdf"
	"github.com/erikdsp/notbibliotek/backend/internal/infrastructure/postgres"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("Error loading .env file: %v", err)
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	sessionCookieSecure := os.Getenv("SESSION_COOKIE_SECURE") != "false"

	allowedOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		log.Fatal("CORS_ALLOWED_ORIGINS is not set")
	}

	storagePath := os.Getenv("LOCAL_FILE_STORAGE_PATH")
	if storagePath == "" {
		log.Fatal("LOCAL_FILE_STORAGE_PATH is not set")
	}

	musicianPasswordHash, err := auth.LoadPasswordHash(os.Getenv("MUSICIAN_PASSWORD_HASH_FILE"))
	if err != nil {
		log.Fatalf("load musician password hash: %v", err)
	}

	adminPasswordHash, err := auth.LoadPasswordHash(os.Getenv("ADMIN_PASSWORD_HASH_FILE"))
	if err != nil {
		log.Fatalf("load admin password hash: %v", err)
	}

	trustedProxyHost := os.Getenv("TRUSTED_PROXY_HOST")

	db, err := postgres.Open(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Wiring
	songRepository := postgres.NewPostgresSongRepository(db)
	songQueryRepository := postgres.NewPostgresSongQueryRepository(db)
	fileRepository := postgres.NewPostgresFileRepository(db)
	scoreRepository := postgres.NewPostgresScoreRepository(db)
	partRepository := postgres.NewPostgresPartRepository(db)
	songVersionRepository := postgres.NewPostgresSongVersionRepository(db)
	instrumentRepository := postgres.NewPostgresInstrumentRepository(db)
	partInstrumentRepository := postgres.NewPostgresPartInstrumentRepository(db)
	concertRepository := postgres.NewPostgresConcertRepository(db)
	concertSongRepository := postgres.NewPostgresConcertSongRepository(db)

	fileStorage := localfilestorage.NewLocalFileStorage(storagePath)

	pdfGenerator := pdf.NewSetlistGenerator()

	fileService := application.NewFileService(
		fileRepository,
		fileStorage,
	)
	songService := application.NewSongService(
		songRepository,
		songQueryRepository,
		fileService,
		instrumentRepository,
		pdfGenerator,
	)
	songVersionService := application.NewSongVersionService(
		songVersionRepository,
		songRepository,
		fileRepository,
		scoreRepository,
		partRepository,
		partInstrumentRepository,
		fileStorage,
	)
	instrumentService := application.NewInstrumentService(
		instrumentRepository,
	)
	concertService := application.NewConcertService(
		concertRepository,
		concertSongRepository,
		songQueryRepository,
		fileService,
		instrumentRepository,
		pdfGenerator,
	)

	songHandler := httpHandler.NewSongHandler(songService)
	songVersionHandler := httpHandler.NewSongVersionHandler(songVersionService)
	fileHandler := httpHandler.NewFileHandler(fileService)
	instrumentHandler := httpHandler.NewInstrumentHandler(instrumentService)
	concertHandler := httpHandler.NewConcertHandler(concertService)
	healthHandler := httpHandler.NewHealthHandler(db)

	customizationDir := "./customization"

	sessions := auth.NewSessionManagers(db, sessionCookieSecure)
	sessions.Musician.ErrorFunc = httpHandler.SessionErrorHandler
	sessions.Admin.ErrorFunc = httpHandler.SessionErrorHandler

	authHandler := httpHandler.NewAuthHandler(
		sessions,
		musicianPasswordHash,
		adminPasswordHash,
	)

	router := httpHandler.NewRouter(
		songHandler,
		songVersionHandler,
		fileHandler,
		instrumentHandler,
		concertHandler,
		healthHandler,
		authHandler,
		sessions,
		customizationDir,
		trustedProxyHost,
	)

	sessionHandler := sessions.Musician.LoadAndSave(
		sessions.Admin.LoadAndSave(router),
	)

	csrfHandler, err := httpHandler.CSRFMiddleware(allowedOrigins, sessionHandler)
	if err != nil {
		log.Fatalf("configure CSRF protection: %v", err)
	}

	corsHandler := httpHandler.CORSMiddleware(allowedOrigins, csrfHandler)

	log.Fatal(http.ListenAndServe(":8080", corsHandler))

}
