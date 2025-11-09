package pgsql

import (
	"fmt"
	"log"
	"os"

	"github.com/jmoiron/sqlx"
)

func Init() (
	*sqlx.DB, error) {
	dbUser := os.Getenv("DATABASE_USER")
	dbPassword := os.Getenv("DATABASE_PASSWORD")
	dbHost := os.Getenv("DATABASE_HOST")
	dbPort := os.Getenv("DATABASE_PORT")
	dbName := os.Getenv("DATABASE_NAME")

	if dbUser == "" || dbPassword == "" || dbHost == "" || dbPort == "" || dbName == "" {
		return nil, fmt.Errorf("database environment variables are not set properly")
	}

	dsn := fmt.Sprintf("user=%s password=%s dbname=%s port=%s host=%s  sslmode=disable", dbUser, dbPassword, dbName, dbPort, dbHost)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Postgresql connected sucessfully")
	return db, nil

}
