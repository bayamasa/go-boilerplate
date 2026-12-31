package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/bayamasa/go-boilerplate/config"
	"github.com/go-sql-driver/mysql"
)

const pingTimeout = 2 * time.Second

type DB struct {
	Read  *sql.DB
	Write *sql.DB
}

func NewDB(c *config.Config) (*DB, error) {
	if c.Database.Host.Write == "" {
		return nil, errors.New("DB_WRITE_HOST is required")
	}

	driverName := "mysql"

	read, err := sql.Open(driverName, buildDSN(c, c.Database.Host.Read))
	if err != nil {
		return nil, fmt.Errorf("failed to open read db: %w", err)
	}

	write, err := sql.Open(driverName, buildDSN(c, c.Database.Host.Write))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("failed to open write db: %w", err), read.Close())
	}

	return &DB{
		Read:  read,
		Write: write,
	}, nil
}

func buildDSN(c *config.Config, host string) string {
	dsn := &mysql.Config{
		DBName:    c.Database.Name,
		User:      c.Database.User,
		Passwd:    c.Database.Password,
		Addr:      net.JoinHostPort(host, c.Database.Port),
		Net:       "tcp",
		ParseTime: true,
		Loc:       time.Local,
	}
	return dsn.FormatDSN()
}

func (d *DB) Close() error {
	return errors.Join(d.Read.Close(), d.Write.Close())
}

func (d *DB) Ping() error {

	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()

	if err := d.Read.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping read db: %w", err)
	}

	if err := d.Write.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping write db: %w", err)
	}

	return nil
}
