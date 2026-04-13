package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

var Log zerolog.Logger

func Init() {
	Log = zerolog.New(os.Stdout).
		With().
		Timestamp().
		Logger()

	zerolog.TimeFieldFormat = time.RFC3339
}