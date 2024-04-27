package main

import (
	"database/sql"
	"fmt"

	"github.com/aws/aws-lambda-go/lambda"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	"github.com/densestvoid/the-amazing-race-score-tracker/utils"
)

type Config struct {
	DatabaseAddr     string
	DatabasePort     string
	DatabaseUser     string
	DatabasePassword string
}

func main() {
	lambda.Start(Handle)
}

func Handle() error {
	var config Config

	config.DatabaseAddr = utils.MustLookupEnv("DB_ADDR")
	config.DatabasePort = utils.MustLookupEnv("DB_PORT")
	config.DatabaseUser = utils.MustLookupEnv("DB_USER")
	config.DatabasePassword = utils.MustLookupEnv("DB_PASSWORD")

	db, err := sql.Open("postgres", fmt.Sprintf(
		"host=%s port=%s user=%s password=%s",
		config.DatabaseAddr,
		config.DatabasePort,
		config.DatabaseUser,
		config.DatabasePassword,
	))
	if err != nil {
		return err
	}
	defer db.Close()

	goose.SetBaseFS(tar.MigrationFiles)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	return goose.Up(db, "migrations")
}
