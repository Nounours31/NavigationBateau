package logger

import (
	"log/slog"
	"testing"
)

func TestLoggerFactoryGetLogger(t *testing.T) {
	LoggerFactoryGetLogger("titi", slog.LevelDebug)
}
