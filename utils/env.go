package utils

import (
	"database/sql"
	"fmt"
	"os"
)

func MustLookupEnv(key string) string {
	env, exists := os.LookupEnv(key)
	if !exists {
		panic(fmt.Sprintf("environment varialbe '%s' not set", key))
	}
	return env
}

func MustConnectToDB(addr, port, user, password string) *sql.DB {
	db, err := sql.Open("postgres", fmt.Sprintf(
		"host=%s port=%s user=%s password=%s",
		addr, port, user, password,
	))
	if err != nil {
		panic(err)
	}

	return db
}
