package main

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestRunStopsOnDatabaseFailure(t *testing.T) {
	t.Setenv("DB_READ_HOST", "reader")
	t.Setenv("DB_WRITE_HOST", "writer")
	t.Setenv("DB_PORT", "3306")
	unavailable := errors.New("database unavailable")
	mysql.RegisterDialContext("tcp", func(context.Context, string) (net.Conn, error) {
		return nil, unavailable
	})
	t.Cleanup(func() { mysql.DeregisterDialContext("tcp") })

	if err := run(); !errors.Is(err, unavailable) {
		t.Fatalf("run() = %v, want database unavailable", err)
	}
}
