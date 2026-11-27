package logger_test

import (
	"log/slog"
	"os"

	logger "sfalogger/sfa/logger"
)

func Example() {
	configFile, err := os.CreateTemp("", "sfalogger-*.yaml")
	if err != nil {
		return
	}
	configPath := configFile.Name()
	defer os.Remove(configPath)

	if _, err := configFile.WriteString("level: info\nformat: text\nadd_source: false\n"); err != nil {
		configFile.Close()
		return
	}
	if err := configFile.Close(); err != nil {
		return
	}

	_, _ = logger.Init(configPath)
	slog.Info("application démarrée")

	appLogger := logger.LoggerFactoryGetLogger("api", slog.LevelDebug)
	appLogger.Debug("requête reçue")

	_ = logger.SetLevel(slog.LevelWarn)
	slog.Info("test Info")
	slog.Error("test Error")
}
