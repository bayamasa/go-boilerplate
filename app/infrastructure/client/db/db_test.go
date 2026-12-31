package db

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/bayamasa/go-boilerplate/config"
	"github.com/go-sql-driver/mysql"
)

func TestNewDBUsesConfiguredHosts(t *testing.T) {
	var got string
	stop := errors.New("stop before connecting")
	mysql.RegisterDialContext("tcp", func(_ context.Context, addr string) (net.Conn, error) {
		got = addr
		return nil, stop
	})
	t.Cleanup(func() { mysql.DeregisterDialContext("tcp") })

	for _, tt := range []struct {
		name, writeHost, wantWrite string
	}{
		{"separate hosts", "writer", "writer:3306"},
		{"shared host", "", "reader:3306"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var cfg config.Config
			cfg.Database.Host.Read = "reader"
			cfg.Database.Host.Write = tt.writeHost
			cfg.Database.Port = "3306"
			pools, err := NewDB(&cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := pools.Close(); err != nil {
					t.Error(err)
				}
			}()

			if err := pools.Read.PingContext(t.Context()); !errors.Is(err, stop) || got != "reader:3306" {
				t.Errorf("read dial = %q, %v, want reader:3306 and dial error", got, err)
			}
			if err := pools.Write.PingContext(t.Context()); !errors.Is(err, stop) || got != tt.wantWrite {
				t.Errorf("write dial = %q, %v, want %s and dial error", got, err, tt.wantWrite)
			}
		})
	}
}
