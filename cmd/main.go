package main

import (
	"clean-go/internal/infrastructure/pgsql"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	log.Println("Environment variables loaded successfully")

	pgdb, err := pgsql.Init()
	if err != nil {
		panic(err)
	}

	if pgdb != nil {
		log.Println("Database connection is good")
	}

	r := gin.Default()

	log.Println("Starting server on :8080")
	r.Run(":8080")
}
