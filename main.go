package main

import (
	"github.com/3n0ugh/message-api/internal/config"
	"os"
)

func main() {
	c, err := config.LoadConfig()
	if err != nil {
		os.Exit(1)
	}

	_ = c
}
