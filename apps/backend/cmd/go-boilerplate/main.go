package main

import (
	"context"
	"net/http"
	"time"

	"github.com/JejurkarYash/go-boilerplate/internal/config"
	"github.com/JejurkarYash/go-boilerplate/internal/logger"
	"github.com/JejurkarYash/go-boilerplate/internal/server"
	"github.com/gin-gonic/gin"
)

func main() {

	// loading configuration from env
	cfg, configErr := config.LoadConfig()
	if configErr != nil {
		panic("failed to load config" + configErr.Error())
	}

	// Initializing the logger
	appLogger := logger.NewLogger(
		cfg.Obeservability.ServiceName,
		cfg.Obeservability.IsProduction(),
		cfg.Obeservability.GetLogLevel(),
	)

	// initializing the server
	srv, err := server.New(cfg, &appLogger)
	if err != nil {
		appLogger.Fatal().Err(err).Msg("Server initialization failed")
	}

	if cfg.Primary.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	//  defining router
	router := gin.Default()
	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "UP",
			"env":    cfg.Primary.Env,
		})
	})

	srv.SetupHTTPServer(router)

	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			appLogger.Fatal().Err(err).Msg("server crashed")
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		appLogger.Fatal().Err(err).Msg("Graceful shutdown failed")
	}
	appLogger.Info().Msg("server exited cleanly ")
}
