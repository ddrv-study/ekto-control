package api

import (
	"context"
	"ekto-control/internal/api/handler"
	"ekto-control/internal/api/middleware"
	"ekto-control/internal/humanize"
	"ekto-control/internal/storage"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Server struct {
	address           string
	storage           storage.Storage
	handler           http.Handler
	logger            *slog.Logger
	readHeaderTimeout time.Duration
	readTimeout       time.Duration
	writeTimeout      time.Duration
	idleTimeout       time.Duration
	maxHeaderBytes    uint64
	mu                sync.Mutex
	active            bool
}

var ErrServerIsActive = errors.New("server is active")

func NewServer(
	addr string,
	storage storage.Storage,
	logger *slog.Logger,
) (*Server, error) {
	staticPrefix := "/api/v1/evidence"
	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/entities", handler.NewUploadDosierHandler(storage, logger))
	mux.Handle("GET /api/v1/entities/{id}", handler.NewGetDosierHandler(logger))
	mux.Handle(fmt.Sprintf("GET %s/{filename}", staticPrefix), handler.NewGetEvidenceHandler(storage, staticPrefix))
	var requestHandler http.Handler = mux
	requestHandler = middleware.NewRecoveryMiddleware(requestHandler, logger)

	return &Server{
		address: addr,
		storage: storage,
		handler: requestHandler,
		logger:  logger,
	}, nil
}

func (s *Server) SetReadHeaderTimeout(timeout time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return ErrServerIsActive
	}
	s.readHeaderTimeout = timeout
	return nil
}

func (s *Server) SetReadTimeout(timeout time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return ErrServerIsActive
	}
	s.readTimeout = timeout
	return nil
}

func (s *Server) SetWriteTimeout(timeout time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return ErrServerIsActive
	}
	s.writeTimeout = timeout
	return nil
}

func (s *Server) SetIdleTimeout(timeout time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return ErrServerIsActive
	}
	s.idleTimeout = timeout
	return nil
}

func (s *Server) SetMaxHeaderBytes(limit uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return ErrServerIsActive
	}
	s.maxHeaderBytes = limit
	return nil
}

func (s *Server) Run() error {
	s.mu.Lock()

	if s.active {
		s.mu.Unlock()
		return ErrServerIsActive
	}

	s.active = true
	s.mu.Unlock()

	logger := s.logger.With(slog.String("fn", "api.Server.Run()"))

	httpServer := &http.Server{
		Addr:    s.address,
		Handler: s.handler,

		ReadHeaderTimeout: s.readHeaderTimeout,
		ReadTimeout:       s.readTimeout,
		WriteTimeout:      s.writeTimeout,
		IdleTimeout:       s.idleTimeout,
		MaxHeaderBytes:    int(s.maxHeaderBytes),
	}

	serverErrors := make(chan error, 1)
	osSignals := make(chan os.Signal, 1)
	signal.Notify(osSignals, syscall.SIGINT, syscall.SIGTERM)

	logger.Info(
		"starting server",
		slog.String("address", s.address),
		slog.String("storage", s.storage.DSN()),
	)
	logger.Debug(
		"server settings",
		slog.String("read_header_timeout", humanize.Duration(httpServer.ReadHeaderTimeout)),
		slog.String("read_timeout", humanize.Duration(httpServer.ReadTimeout)),
		slog.String("write_timeout", humanize.Duration(httpServer.WriteTimeout)),
		slog.String("idle_timeout", humanize.Duration(httpServer.IdleTimeout)),
		slog.String("max_header_bytes", humanize.Bytes(s.maxHeaderBytes)),
	)

	go func() {
		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		logger.Error("server failed", slog.String("error", err.Error()))
		return err
	case sig := <-osSignals:
		logger.Info("OS signal received. shutdown", slog.String("signal", sig.String()))

		const gracefulTimeout = 10 * time.Second
		ctx, cancel := context.WithTimeout(context.Background(), gracefulTimeout)
		defer cancel()

		if err := httpServer.Shutdown(ctx); err != nil {
			logger.Error("graceful shutdown failed", slog.String("error", err.Error()))

			if closeErr := httpServer.Close(); closeErr != nil {
				logger.Error("forceful shutdown failed", slog.String("error", closeErr.Error()))
			}
			return err
		}

		logger.Info("graceful shutdown completed successfully")
	}
	return nil
}
