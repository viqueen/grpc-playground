package main

import (
	"github.com/viqueen/grpc-playground/config"
	"google.golang.org/grpc"
)

type ServiceRegistrar func(*grpc.Server, *dependencies)

func setupRouter(cfg config.Config, deps *dependencies, services ...ServiceRegistrar) *grpc.Server {
	server := grpc.NewServer()

	for _, registerService := range services {
		registerService(server, deps)
	}

	return server
}
