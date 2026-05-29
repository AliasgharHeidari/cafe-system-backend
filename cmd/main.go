package main

import (
	"cafe/config"
	"cafe/internal/api/server"
	postgres "cafe/internal/repository"
)

func main() {
	cfg, err := config.Load("./config/config.yaml")
	if err != nil {
		panic(err)
	}
	postgres.InitDB(cfg.Database)
	postgres.AutoMigrate()

	server.Start(cfg.Server)
}
