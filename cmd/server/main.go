package main

import (
	"github.com/viqueen/grpc-playground/config"
	"log"
)

func main() {
	cfg := config.Load()

	conns, err := setupConnections(cfg)
	if err != nil {
		log.Fatalf("failed to setup connections: %v", err)
	}

	deps, err := setupDependencies(cfg, conns)
	if err != nil {
		log.Fatalf("failed to setup dependencies: %v", err)
	}

	server := setupRouter(cfg, deps)

	startServer(cfg, server)
}
