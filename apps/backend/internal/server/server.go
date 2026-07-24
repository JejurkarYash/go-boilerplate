package server

import (
	"net/http"

	"github.com/JejurkarYash/go-boilerplate/internal/config"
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



