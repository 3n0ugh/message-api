package main

import (
	"github.com/3n0ugh/message-api/internal/config"
	"github.com/3n0ugh/message-api/internal/logger"
	"log/slog"
	"os"
)

func main() {
	logger.InitLogger(slog.LevelInfo)

	c, err := config.LoadConfig()
	if err != nil {
		logger.Error("config load", "error", err.Error())
		os.Exit(1)
	}

	_ = c
}
