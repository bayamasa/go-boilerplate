package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bayamasa/go-boilerplate/app/infrastructure/client/db"
	"golang.org/x/sync/errgroup"
)

const (
	readTimeoutDefaultSec = 5
)

type Server struct {
	http.Server
}

func NewServer(port string, db *db.DB) *Server {

	return &Server{
		http.Server{
			Addr:        ":" + port,
			Handler:     NewMux(db),
			ReadTimeout: readTimeout(),
		}}
}

func readTimeout() time.Duration {
	var readTimeout time.Duration
	envReadTimeout := os.Getenv("REQUEST_READ_TIMEOUT")

	readTimeout, err := time.ParseDuration(envReadTimeout)
	if err != nil {
		readTimeout = readTimeoutDefaultSec * time.Second
	}
	return readTimeout
}

func (s *Server) Run() error {
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	eg, serveCtx := errgroup.WithContext(signalCtx)
	eg.Go(s.ListenAndServe)
	<-serveCtx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	shutdownErr := s.Shutdown(ctx)
	return joinServerErrors(eg.Wait(), shutdownErr)
}

func joinServerErrors(serveErr, shutdownErr error) error {
	if shutdownErr != nil {
		shutdownErr = fmt.Errorf("failed to gracefully shutdown: %w", shutdownErr)
	}
	if serveErr == nil || errors.Is(serveErr, http.ErrServerClosed) {
		return shutdownErr
	}
	return errors.Join(fmt.Errorf("Server error: %w", serveErr), shutdownErr)
}
