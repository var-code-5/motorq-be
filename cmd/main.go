package main

import (
	"net/http"
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/var-code-5/motorq-be/internal/routes"

	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	log.SetOutput(os.Stdout)
	// log.SetFormatter(&log.JSONFormatter{}) // uncomment this line to use JSON format for logs

	logLevel, err := log.ParseLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		logLevel = log.InfoLevel
	}

	log.SetLevel(logLevel)
}

func main() {
	router := routes.Router()
	log.Info("Router initialized successfully")
	log.Info("Starting server on :3000")
	log.Fatal(http.ListenAndServe(":3000", router))
}