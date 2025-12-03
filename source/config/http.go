package config

import (
	"TestProject/source/internal/transport"
	"os"
)

func NewHttpConfig() *transport.HttpConfig {
	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = "8080"
	}

	return &transport.HttpConfig{Port: port}
}




