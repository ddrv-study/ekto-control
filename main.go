package main

import (
	"ekto-control/internal/analytics"
	"ekto-control/internal/api"
	"ekto-control/internal/api/route"
	"ekto-control/internal/config"
	"ekto-control/internal/storage"
	"fmt"
	"log/slog"
	"os"
	"time"
)

func main() {
	config, err := config.Read()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	maxLogLevel := new(slog.LevelVar)
	maxLogLevel.Set(slog.LevelInfo)
	if config.Debug() {
		maxLogLevel.Set(slog.LevelDebug)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: maxLogLevel,
	}))

	dataStorage, err := storage.NewFileStorage(config.StorageDir())
	if err != nil {
		logger.Error("can not create storage", slog.String("error", err.Error()))
		os.Exit(1)
	}

	urlGenerator := route.New("/api/v1")

	analytics := analytics.New(logger)

	server, err := api.NewServer(
		fmt.Sprintf("%s:%d", config.Host(), config.Port()),
		urlGenerator,
		dataStorage,
		analytics,
		logger,
	)

	logger = logger.With(slog.String("fn", "main()"))
	logger.Debug("Debug mode enabled")

	if err != nil {
		logger.Error("can not create server", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if err := server.SetReadHeaderTimeout(time.Second * 2); err != nil {
		logger.Warn(
			"server parameter setting error",
			slog.String("parameter", "readHeaderTimeout"),
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	if err := server.SetReadTimeout(time.Second * 5); err != nil {
		logger.Warn(
			"server parameter setting error",
			slog.String("parameter", "readTimeout"),
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	if err := server.SetWriteTimeout(time.Second * 10); err != nil {
		logger.Warn(
			"server parameter setting error",
			slog.String("parameter", "writeTimeout"),
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	if err := server.SetIdleTimeout(time.Second * 120); err != nil {
		logger.Warn(
			"server parameter setting error",
			slog.String("parameter", "idleTimeout"),
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	if err := server.SetMaxHeaderBytes(20 << 20); err != nil {
		logger.Warn(
			"server parameter setting error",
			slog.String("parameter", "maxHeaderBytes"),
			slog.String("error", err.Error()),
		)
		os.Exit(1)
	}

	if err := server.Run(); err != nil {
		os.Exit(1)
	}
}
