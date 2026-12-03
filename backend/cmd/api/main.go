package main

import (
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
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	allowedOrigin := os.Getenv("CORS_ALLOWED_ORIGIN")
	if allowedOrigin == "" {
		log.Fatal("CORS_ALLOWED_ORIGIN is not set")
	}

	storagePath := os.Getenv("LOCAL_FILE_STORAGE_PATH")
	if storagePath == "" {
		log.Fatal("LOCAL_FILE_STORAGE_PATH is not set")
	}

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

	customizationDir := "./customization"

	router := httpHandler.NewRouter(
		songHandler,
		songVersionHandler,
		fileHandler,
		instrumentHandler,
		concertHandler,
		customizationDir,
	)

	sessions := auth.NewSessionManagers(db)
	sessionHandler := sessions.Musician.LoadAndSave(
		sessions.Admin.LoadAndSave(router),
	)

	corsHandler := httpHandler.CORSMiddleware(allowedOrigin, sessionHandler)

	log.Fatal(http.ListenAndServe(":8080", corsHandler))

}
