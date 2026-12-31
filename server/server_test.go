package server

import (
	"errors"
	"net"
	"testing"
)

func TestRunReturnsListenError(t *testing.T) {
	s := NewServer("65536", nil)
	err := s.Run()
	if _, ok := errors.AsType[*net.OpError](err); !ok {
		t.Fatalf("Run() = %v, want a listen error", err)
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
