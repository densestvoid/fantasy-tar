package main

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/images"
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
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
		panic("environment variable 'DB_PASSWORD' not set")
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
	authMiddleware := users.NewAuthorizerMiddleware(userRepo)

	// No home screen yet, route to seasons list
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/seasons", http.StatusSeeOther)
	})

	// Handlers for /assets
	mux.Handle("/assets/*", http.FileServer(http.FS(tar.AssetFiles)))

	// Handler for `/auth``
	mux.Route("/auth", users.NewAuthMux(userRepo))

	// Handlers for `/users`
	mux.Route("/user", users.NewUserMux(userRepo, authMiddleware))

	// Handlers for `/players`
	mux.Route("/player", users.NewPlayerMux(userRepo, authMiddleware))

	// Handlers for `/seasons`
	mux.Route("/seasons", seasons.NewMux(seasonRepo, authMiddleware))

	// Handlers for `/team-images`
	mux.Route("/team-images", images.NewMux(imageRepo))

	loggedMux := &LoggingHandler{
		Handler: mux,
		logger:  *log.New(os.Stdout, "", log.Llongfile),
	}

	if err := http.ListenAndServe(":80", loggedMux); err != nil {
		panic(err)
	}
}

type LoggingHandler struct {
	http.Handler
	logger log.Logger
}

type LoggingResponseWriter struct {
	http.ResponseWriter
	StatusCode int
}

func (w *LoggingResponseWriter) WriteHeader(statusCode int) {
	w.StatusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (h *LoggingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	loggingResponseWriter := &LoggingResponseWriter{ResponseWriter: w}
	h.Handler.ServeHTTP(loggingResponseWriter, r)
	h.logger.Printf("%s -> (%d) %s %s", r.RemoteAddr, loggingResponseWriter.StatusCode, r.Method, r.RequestURI)
}
