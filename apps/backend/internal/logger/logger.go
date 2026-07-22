package logger

import (
	"os"

	"github.com/rs/zerolog"
)

// Initializing New Logger
func NewLogger(serviceName string, isProduction bool, level string) zerolog.Logger {

	zerolog.TimeFieldFormat = "2006-01-02 15:04:05"
	var logLevel zerolog.Level

	switch level {
	case "debug":
		logLevel = zerolog.DebugLevel
	case "info":
		logLevel = zerolog.InfoLevel
	case "warn":
		logLevel = zerolog.WarnLevel
	case "error":
		logLevel = zerolog.ErrorLevel

	default:
		logLevel = zerolog.InfoLevel
	}

	// if the enviroment is production then we need JSON
	if isProduction {
		return zerolog.New(os.Stdout).Level(logLevel).With().Timestamp().Str("service", serviceName).Logger()
	}

	// setting logger for development
	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "2006-01-02 15:04:05",
	}

	return zerolog.New(consoleWriter).Level(logLevel).With().Timestamp().Str("service", serviceName).Logger()
}
