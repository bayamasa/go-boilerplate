package main

import (
	"errors"
	"log"

	"github.com/bayamasa/go-boilerplate/app/infrastructure/client/db"
	"github.com/bayamasa/go-boilerplate/config"
	"github.com/bayamasa/go-boilerplate/server"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	cfg, err := config.NewConfig()
	if err != nil {
		return err
	}

	pools, err := db.NewDB(cfg)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, pools.Close())
	}()

	if err = pools.Ping(); err != nil {
		return err
	}

	return server.NewServer("8080", pools).Run()
}
