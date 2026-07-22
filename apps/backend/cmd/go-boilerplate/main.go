package main

import (
	"fmt"
	"log"

	"github.com/JejurkarYash/go-boilerplate/internal/config"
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

	appLogger.Info().Msg("logger testing")
}
