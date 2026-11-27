package logger

import (
	"fmt"
	"log/slog"
	"os"
)

var loggers map[string]slog.Logger = make(map[string]slog.Logger)

// LoggerFactoryGetLogger retourne le logger nommé demandé.
//
// Les loggers sont mis en cache par nom. Une nouvelle création utilise level
// comme niveau minimal et ajoute le nom au champ [Nom]. Lorsque aucun logger
// dynamique n'a encore été configuré, la fonction utilise un handler JSON sur
// la sortie standard.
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
