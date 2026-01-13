package main

import (
	"fmt"
	"github.com/viqueen/grpc-playground/config"
	"google.golang.org/grpc"
	"log"
	"net"
	"time"
)

const (
	ReadTimeout  = 5 * time.Second
	WriteTimeout = 10 * time.Second
	IdleTimeout  = 120 * time.Second
)

func startServer(cfg config.Config, server *grpc.Server) {
	address := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", address, err)
	}

	log.Printf("Starting gRPC server on %s", address)
	if err := server.Serve(listener); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
