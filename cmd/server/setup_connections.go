package main

import (
	"github.com/viqueen/grpc-playground/config"
)

type connections struct {
}

func setupConnections(_ config.Config) (*connections, error) {
	return &connections{}, nil
}
