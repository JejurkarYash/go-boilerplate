package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/JejurkarYash/go-boilerplate/internal/config"
	"github.com/JejurkarYash/go-boilerplate/internal/database"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type Server struct {
	Config     *config.Config
	Logger     *zerolog.Logger
	DB         *gorm.DB
	Redis      *redis.Client
	httpServer *http.Server
}

func New(cfg *config.Config, logger *zerolog.Logger) (*Server, error) {

	//   instantiate DB
	db, err := database.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database %w", err)
	}

	return &Server{
		Logger: logger,
		DB:     db,
		Config: cfg,
	}, nil

}

// setting up HTTP Server
func (s *Server) SetupHTTPServer(handler http.Handler) {
	s.httpServer = &http.Server{
		Addr:         ":" + s.Config.Server.Port,
		Handler:      handler,
		ReadTimeout:  time.Duration(s.Config.Server.ReadTimeout)*time.Second,
		WriteTimeout: time.Duration(s.Config.Server.WriteTimeout)*time.Second,
		IdleTimeout:  time.Duration(s.Config.Server.IdleTimeout)*time.Second,
	}
}

// start the http server
func (s *Server) Start() error {
	if s.httpServer == nil {
		return errors.New("HTTP Server is not initialized")
	}

	s.Logger.Info().
		Str("port", s.Config.Server.Port).
		Str("env", s.Config.Primary.Env).
		Msg("starting server")

	return s.httpServer.ListenAndServe()
}

// handling graceful shutdown
func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown the server", err)
	}

	sqlDB, err := s.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying db connection", err)
	}

	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("failed to close the db connection", err)
	}

	s.Logger.Info().Msg("Database connection cleanly closed")
	return nil
}
