package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
)

type Config struct {
	DatabaseAddr     string
	DatabasePort     string
	DatabaseUser     string
	DatabasePassword string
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

	config.DatabaseUser, ok = os.LookupEnv("DB_USER")
	if !ok {
		panic("environment variable 'DB_USER' not set")
	}

	config.DatabasePassword, ok = os.LookupEnv("DB_PASSWORD")
	if !ok {
		panic("environment variable 'DB_PASSWORD' not set")
	}

	db, err := sql.Open("postgres", fmt.Sprintf(
		"host=%s port=%s user=%s password=%s",
		config.DatabaseAddr,
		config.DatabasePort,
		config.DatabaseUser,
		config.DatabasePassword,
	))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	goose.SetBaseFS(tar.MigrationFiles)

	if err := goose.SetDialect("postgres"); err != nil {
		panic(err)
	}

	if err := goose.Up(db, "migrations"); err != nil {
		panic(err)
	}
}
