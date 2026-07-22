package config

import (
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	_ "github.com/joho/godotenv/autoload"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
	"github.com/rs/zerolog"
)

type Config struct {
	Primary        Primary               `koanf:"primary" validate:"required"`
	Server         ServerConfig          `koanf:"server" validate:"required"`
	Database       DatabaseConfig        `konf:"database" validate:"required"`
	Redis          RedisConfig           `koanf:"redis" validate:"required"`
	Auth           AuthConfig            `koanf:"auth" validate:"required"`
	Obeservability *ObeservabilityConfig `koanf:"obervability" validate:"required"`
}

// (App Enviroment , port , App Name)
type Primary struct {
	Env string `koanf:"env" validate:"required"`
}

// server configuration
type ServerConfig struct {
	Port               string   `koanf:"port" validate:"required"`
	ReadTimeout        int      `koanf:"readTimeout" validate:"required"`
	WriteTimeout       int      `koanf:"writeTimeout" validate:"required"`
	IdleTimeout        int      `koanf:"idleTimeOut" validate:"required"`
	CORSAllowedOrigins []string `koanf:"corsAllowedOrigins" validate:"required"`
}

// database config
type DatabaseConfig struct {
	Host            string `koanf:"host" validate:"required"`
	Port            int    `koanf:"port" validate:"required"`
	User            string `koanf:"user" validate:"required"`
	Password        string `koanf:"password" validate:"required"`
	Name            string `koanf:"name" validate:"required"`
	SSLMode         string `koanf:"sslMode" validate:"required"`
	MaxOpenConn     int    `koanf:"maxOpenConn" validate:"required"`
	MaxIdleConn     int    `koanf:"maxIdleConn" validate:"required"`
	ConnMaxLifetime int    `koanf:"connMaxLifetime" validate:"required" `
	ConnMaxIdleTime int    `koanf:"connMaxIdleTime" validate:"required"`
}

type RedisConfig struct {
	Address string `koanf:"address" validate:"required"`
}

type AuthConfig struct {
	SecretyKey string `koanf:"secretKey" validate:"required"`
}

// function to load all configuarations

func LoadConfig() (*Config, error) {

	// logger init
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).With().Timestamp().Logger()

	// koanf init (configuaration init)
	k := koanf.New(".")

	err := k.Load(env.Provider("GOTEMPLATE_", ".", func(s string) string {
		return strings.ToLower(strings.TrimPrefix(s, "GOTEMPLATE_"))
	}), nil)

	if err != nil {
		logger.Fatal().Err(err).Msg("could not load the initial env variables")

	}

	mainConfig := &Config{}

	err = k.Unmarshal("", mainConfig)
	if err != nil {
		logger.Fatal().Err(err).Msg("could not unmarshal mainconfig")
	}

	// validator configuaration
	validate := validator.New()

	err = validate.Struct(mainConfig)
	if err != nil {
		logger.Fatal().Err(err).Msg("config validation failed")
	}

	// obervability config (if not provided setting it to default one )
	if mainConfig.Obeservability == nil {
		mainConfig.Obeservability = DefaultObervabilityConfig()
	}

	// overidding the service name from primary config
	mainConfig.Obeservability.ServiceName = "Test"
	mainConfig.Obeservability.Enviroment = mainConfig.Primary.Env

	// validate obervability config
	if err := mainConfig.Obeservability.Validate(); err != nil {
		logger.Fatal().Err(err).Msg("invalid observability config")
	}

	return mainConfig, nil
}
