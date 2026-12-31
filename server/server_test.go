package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"testing"
)

func TestRunReturnsListenError(t *testing.T) {
	s := NewServer("65536", nil)
	err := s.Run()
	if _, ok := errors.AsType[*net.OpError](err); !ok {
		t.Fatalf("Run() = %v, want a listen error", err)
	}
	if !strings.HasPrefix(err.Error(), "Server error: ") {
		t.Errorf("missing server error context: %v", err)
	}
}

func TestRunAfterShutdown(t *testing.T) {
	s := NewServer("0", nil)
	if err := s.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := s.Run(); err != nil {
		t.Fatalf("Run() after shutdown = %v, want nil", err)
	}
}

func TestJoinServerErrorsPreservesBothCauses(t *testing.T) {
	err := joinServerErrors(net.ErrClosed, context.DeadlineExceeded)
	if !errors.Is(err, net.ErrClosed) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("missing error cause: %v", err)
	}
}

func TestJoinServerErrorsOnShutdownTimeout(t *testing.T) {
	err := joinServerErrors(http.ErrServerClosed, context.DeadlineExceeded)
	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("want only the shutdown timeout, got %v", err)
	}
	if !strings.HasPrefix(err.Error(), "failed to gracefully shutdown: ") {
		t.Errorf("missing shutdown error context: %v", err)
	}
}
