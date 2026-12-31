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

	var cfg config.Config
	cfg.Database.Host.Read = "reader"
	cfg.Database.Host.Write = "writer"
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
	if err := pools.Write.PingContext(t.Context()); !errors.Is(err, stop) || got != "writer:3306" {
		t.Errorf("write dial = %q, %v, want writer:3306 and dial error", got, err)
	}
}

func TestNewDBRequiresWriteHost(t *testing.T) {
	var cfg config.Config
	cfg.Database.Host.Read = "reader"
	cfg.Database.Port = "3306"
	if pools, err := NewDB(&cfg); err == nil {
		_ = pools.Close()
		t.Fatal("NewDB succeeded without a write host")
	}
}
