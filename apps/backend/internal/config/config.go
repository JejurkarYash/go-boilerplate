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
	Database       DatabaseConfig        `koanf:"database" validate:"required"`
	Redis          RedisConfig           `koanf:"redis" validate:"required"`
	Auth           AuthConfig            `koanf:"auth" validate:"required"`
	Obeservability *ObeservabilityConfig `koanf:"observability"`
	Integration    IntegrationConfig     `koanf:"intigration"`
}

// (App Environment, port, App Name)
type Primary struct {
	Env string `koanf:"env" validate:"required"`
}

// server configuration
type ServerConfig struct {
	Port               string   `koanf:"port" validate:"required"`
	ReadTimeout        int      `koanf:"read_timeout" validate:"required"`
	WriteTimeout       int      `koanf:"write_timeout" validate:"required"`
	IdleTimeout        int      `koanf:"idle_timeout" validate:"required"`
	CORSAllowedOrigins []string `koanf:"cors_allowed_origins" validate:"required"`
}

// database config
type DatabaseConfig struct {
	Host            string `koanf:"host" validate:"required"`
	Port            int    `koanf:"port" validate:"required"`
	User            string `koanf:"user" validate:"required"`
	Password        string `koanf:"password" validate:"required"`
	Name            string `koanf:"name" validate:"required"`
	SSLMode         string `koanf:"ssl_mode" validate:"required"`
	MaxOpenConn     int    `koanf:"max_open_conn" validate:"required"`
	MaxIdleConn     int    `koanf:"max_idle_conn" validate:"required"`
	ConnMaxLifetime int    `koanf:"conn_max_lifetime" validate:"required"`
	ConnMaxIdleTime int    `koanf:"conn_max_idle_time" validate:"required"`
}

type RedisConfig struct {
	Address string `koanf:"address" validate:"required"`
}

type IntegrationConfig struct {
	ResentAPIKey string `koanf:"resendAPIKey"`
}

type AuthConfig struct {
	SecretyKey string `koanf:"secret_key" validate:"required"`
}

// function to load all configuarations

func LoadConfig() (*Config, error) {

	// logger init
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).With().Timestamp().Logger()

	// koanf init (configuaration init)
	k := koanf.New(".")

	err := k.Load(env.Provider("GOTEMPLATE_", ".", func(s string) string {
		return strings.Replace(
			strings.ToLower(strings.TrimPrefix(s, "GOTEMPLATE_")),
			"__",
			".",
			-1,
		)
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
