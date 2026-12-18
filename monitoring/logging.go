package monitoring

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var (
	logger zerolog.Logger
)

func InitLogging() {
	zerolog.TimeFieldFormat = time.RFC3339
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	// Pretty console output for development
	if os.Getenv("ENV") != "production" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})
	}

	logger = log.With().Str("service", "dtp").Logger()
	log.Logger = logger
}

func GetLogger() zerolog.Logger {
	return logger
}

// Structured logging helpers
func LogError(err error, msg string, fields ...interface{}) {
	log.Error().Err(err).Fields(map[string]interface{}{"fields": fields}).Msg(msg)
}

func LogInfo(msg string, fields ...interface{}) {
	log.Info().Fields(map[string]interface{}{"fields": fields}).Msg(msg)
}

func LogWarn(msg string, fields ...interface{}) {
	log.Warn().Fields(map[string]interface{}{"fields": fields}).Msg(msg)
}

func LogDebug(msg string, fields ...interface{}) {
	log.Debug().Fields(map[string]interface{}{"fields": fields}).Msg(msg)
}

func LogFatal(err error, msg string, fields ...interface{}) {
	log.Fatal().Err(err).Fields(map[string]interface{}{"fields": fields}).Msg(msg)
}