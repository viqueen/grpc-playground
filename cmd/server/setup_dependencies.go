package main

import "github.com/viqueen/grpc-playground/config"

type dependencies struct {
}

func setupDependencies(_ config.Config, conn *connections) (*dependencies, error) {
	return &dependencies{}, nil
}
