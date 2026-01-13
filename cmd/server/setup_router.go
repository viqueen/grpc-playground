package main

import (
	"github.com/viqueen/grpc-playground/config"
	apiprojectmgtv1 "github.com/viqueen/grpc-playground/internal/api/projectmgt/v1"
	apiusermgtv1 "github.com/viqueen/grpc-playground/internal/api/usermgt/v1"
	"google.golang.org/grpc"
)

func setupRouter(_ config.Config, _ *dependencies) *grpc.Server {
	server := grpc.NewServer()

	apiusermgtv1.Register(server, apiusermgtv1.Dependencies{})
	apiprojectmgtv1.Register(server, apiprojectmgtv1.Dependencies{})

	return server
}
