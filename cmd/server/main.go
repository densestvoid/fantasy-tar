package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/seasons"
	"github.com/densestvoid/the-amazing-race-score-tracker/users"
)

var homeTemplate = tar.InitTemplate("base.html", "home.html")

func main() {
	db, err := sql.Open("postgres", fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		"localhost",
		"5432",
		"postgres",
		"password",
		"postgres",
	))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	userRepo := users.NewRepository(db)
	seasonRepo := seasons.NewRepository(db)

	mux := chi.NewMux()

	// No home screen yet, route to seasons list
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/seasons", http.StatusSeeOther)
	})

	// Handlers for /assets
	mux.Handle("/assets/*", http.FileServer(http.FS(tar.AssetFiles)))

	// Handler for `/auth``
	mux.Route("/auth", users.NewAuthMux(userRepo))

	// Handlers for `/players`
	mux.Route("/leaderboard", users.NewPlayerMux(userRepo))

	// Handlers for `/seasons`
	mux.Route("/seasons", seasons.NewMux(seasonRepo, users.NewAuthorizerMiddleware(userRepo)))

	loggedMux := &LoggingHandler{
		Handler: mux,
		logger:  *log.New(os.Stdout, "", log.Llongfile),
	}

	if err := http.ListenAndServe("localhost:80", loggedMux); err != nil {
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
