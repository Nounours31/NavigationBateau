package logger

import (
	"fmt"
	"log/slog"
	"os"
)

var loggers map[string]slog.Logger = make(map[string]slog.Logger)

func LoggerFactoryGetLogger(name string, level slog.Level) slog.Logger {
	if logger, err := loggers[name]; err {
		fmt.Fprintf(os.Stderr, "==> Get logger %s \n", name)
		return logger
	}

	fmt.Fprintf(os.Stderr, "==> Create logger %s logger level to: %d\n", name, level)

	if handler, err := getHandler(configAsGlobalVar, &level); err == nil {
		var logger *slog.Logger = slog.New(handler).With("[Nom]", name)
		loggers[name] = *logger
	} else {
		var logger *slog.Logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: level})).With("[Nom]", name)
		loggers[name] = *logger
	}
	return loggers[name]
}
