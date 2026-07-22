package main

import (
	"fmt"
	"log"

	"github.com/JejurkarYash/go-boilerplate/internal/config"
	"github.com/JejurkarYash/go-boilerplate/internal/database"
	"github.com/JejurkarYash/go-boilerplate/internal/logger"
)

func main() {
	fmt.Println("Hello World")

	// loading configuration from env
	cfg, configErr := config.LoadConfig()
	if configErr != nil {
		log.Fatal(configErr)
	}

	// Initializing the logger
	appLogger := logger.NewLogger(
		cfg.Obeservability.ServiceName,
		cfg.Obeservability.IsProduction(),
		cfg.Obeservability.GetLogLevel(),
	)

	// Initalizing Db
	db, dbErr := database.New(cfg)
	if dbErr != nil {
		appLogger.Fatal().Err(dbErr).Msg("Database connection failed")
	}
	sqlDB, err := db.DB()
	if err != nil {
		appLogger.Fatal().Err(err).Msg("sqlDB error")
	}
	sqlDB.Ping()

	appLogger.Info().Msg("Database succesfully connected")
}
