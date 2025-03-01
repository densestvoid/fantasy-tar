package main

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	imageData "github.com/densestvoid/the-amazing-race-score-tracker/data/image"
	playerData "github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	seasonData "github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	sessionData "github.com/densestvoid/the-amazing-race-score-tracker/data/session"
	userData "github.com/densestvoid/the-amazing-race-score-tracker/data/user"
	"github.com/densestvoid/the-amazing-race-score-tracker/rest"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/deleter"
	imageService "github.com/densestvoid/the-amazing-race-score-tracker/services/image"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/season"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/validation"
)

type Config struct {
	DatabaseAddr     string
	DatabasePort     string
	DatabaseName     string
	DatabaseUser     string
	DatabasePassword string

	ImageDirectory string
}

func main() {
	var config Config
	var ok bool

	config.DatabaseAddr, ok = os.LookupEnv("DB_ADDR")
	if !ok {
		panic("environment variable 'DB_ADDR' not set")
	}

	config.DatabasePort, ok = os.LookupEnv("DB_PORT")
	if !ok {
		panic("environment variable 'DB_PORT' not set")
	}

	config.DatabaseName, ok = os.LookupEnv("DB_NAME")
	if !ok {
		panic("environment variable 'DB_NAME' not set")
	}

	config.DatabaseUser, ok = os.LookupEnv("DB_USER")
	if !ok {
		panic("environment variable 'DB_USER' not set")
	}

	dbPasswordBase64, ok := os.LookupEnv("DB_PASSWORD")
	if !ok {
		panic("environment variable 'DB_PASSWORD' not set")
	}

	dbPasswordBytes, err := base64.StdEncoding.DecodeString(dbPasswordBase64)
	if err != nil {
		panic(err)
	}

	config.DatabasePassword = string(dbPasswordBytes)

	config.ImageDirectory, ok = os.LookupEnv("IMAGE_DIRECTORY")
	if !ok {
		panic("environment variable 'IMAGE_DIRECTORY' not set")
	}

	db, err := sql.Open("postgres", fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DatabaseAddr,
		config.DatabasePort,
		config.DatabaseUser,
		config.DatabasePassword,
		config.DatabaseName,
	))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err := os.MkdirAll(config.ImageDirectory, os.ModeDir); err != nil {
		panic(err)
	}

	playerRepo := playerData.NewSQLRepository(db)
	playerManager := player.NewManager(playerRepo)
	playerMiddleware := rest.NewPlayerMiddleware(playerRepo)

	userRepo := userData.NewSQLRepository(db)
	userManager := user.NewManager(userRepo, playerRepo, &validation.EmailValidator{}, &validation.PasswordValidator{})

	seasonRepo := seasonData.NewRepository(db)

	imageRepo := imageData.NewSQLRepository(db)
	imageStore := imageService.NewLocalStore(config.ImageDirectory)

	sessionRepo := sessionData.NewSQLRepository(db)
	sessionManager := session.NewManager(sessionRepo, userRepo)
	sessionMiddleware := rest.NewSessionMiddleware(sessionManager, userManager)

	seasonManager := season.NewManager(seasonRepo)
	deleterService := deleter.NewDeleter(
		userManager,
		playerManager,
		sessionManager,
		seasonManager,
	)

	mux := chi.NewMux()

	// No home screen yet, route to seasons list
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/seasons", http.StatusSeeOther)
	})

	// Handlers for /assets
	mux.Handle("/assets/*", middleware.SetHeader("Cache-Control", "max-age=86400")(
		http.FileServer(http.FS(tar.AssetFiles)),
	))

	// Handlers for favicons
	mux.Handle("/*", middleware.SetHeader("Cache-Control", "max-age=86400")(
		http.FileServer(http.FS(tar.FaviconFile)),
	))

	// Handler for `/auth``
	authEndpoints := rest.NewAuthEndpoints(sessionMiddleware, userManager, sessionManager)
	mux.Route("/auth", authEndpoints.NewMux())

	// Handlers for `/users`
	userEndpoints := rest.NewUserEndpoints(sessionMiddleware, userManager, playerManager, deleterService)
	mux.Route("/users", userEndpoints.NewMux())

	// Handlers for `/players`
	playerEndpoints := rest.NewPlayerEndpoints(sessionMiddleware, playerMiddleware, playerManager)
	mux.Route("/players", playerEndpoints.NewMux())

	// Handlers for `/seasons`
	mux.Route("/seasons", rest.NewSeasonMux(sessionManager, seasonRepo, userManager, playerRepo))

	// Handlers for `/image`
	imageEndpoints := rest.NewImageEndpoints(*seasonRepo, imageRepo, imageStore)
	mux.Route("/image/{team-id}", imageEndpoints.NewMux())

	// Handlers for `/team-image`
	teamImageEndpoints := rest.NewTeamImageEndpoints(imageEndpoints, seasonRepo)
	mux.Route("/team-image", teamImageEndpoints.NewMux())

	// Handler for `/components`
	componentsEndpoints := rest.NewComponentEndpoints(sessionManager, userManager, playerRepo)
	mux.Route("/components", componentsEndpoints.NewMux())

	loggedMux := middleware.Logger(mux)

	server := http.Server{
		Addr:         ":8080",
		Handler:      loggedMux,
		ReadTimeout:  time.Second * 500,
		WriteTimeout: time.Second * 500,
		IdleTimeout:  time.Second * 500,
	}

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
