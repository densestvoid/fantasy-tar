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
	"github.com/densestvoid/the-amazing-race-score-tracker/images"
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	seasonsrest "github.com/densestvoid/the-amazing-race-score-tracker/seasons/rest"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
	usersrest "github.com/densestvoid/the-amazing-race-score-tracker/users/rest"
)

// var homeTemplate = tar.InitTemplate("base.html", "home.html")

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

	userRepo := users.NewRepository(db)
	seasonRepo := seasons.NewRepository(db)
	imageRepo := images.NewRepository(config.ImageDirectory, db)

	mux := chi.NewMux()

	authorizer := usersrest.NewAuthorizer(userRepo)

	// No home screen yet, route to seasons list
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/seasons", http.StatusSeeOther)
	})

	// Handlers for /assets
	mux.Handle("/assets/*", middleware.SetHeader("Cache-Control", "max-age=86400")(
		http.FileServer(http.FS(tar.AssetFiles)),
	))

	// Handler for `/auth``
	mux.Route("/auth", usersrest.NewAuthMux(userRepo, authorizer))

	// Handlers for `/users`
	mux.Route("/user", usersrest.NewUserMux(userRepo, authorizer))

	// Handlers for `/players`
	mux.Route("/player", usersrest.NewPlayerMux(userRepo, authorizer))

	// Handlers for `/seasons`
	mux.Route("/seasons", seasonsrest.NewSeasonMux(seasonRepo, userRepo, authorizer))

	// Handlers for `/team-images`
	mux.Route("/team-images", images.NewMux(imageRepo))

	loggedMux := middleware.Logger(mux)

	server := http.Server{
		Addr:         ":80",
		Handler:      loggedMux,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		IdleTimeout:  time.Second * 5,
	}

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
