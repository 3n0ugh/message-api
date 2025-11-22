package main

import (
	"context"
	"github.com/3n0ugh/message-api/internal/config"
	"github.com/3n0ugh/message-api/internal/logger"
	"github.com/3n0ugh/message-api/internal/persistence/postgresql"
	"github.com/jackc/pgx/v5/pgxpool"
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

	ctx := context.Background()
	dbPool, err := pgxpool.New(ctx, c.GetPostgresqlDSN())
	if err != nil {
		logger.Error("postgresql connection", "error", err.Error())
		os.Exit(1)
	}
	defer dbPool.Close()

	if err = dbPool.Ping(ctx); err != nil {
		logger.Error("postgresql ping", "error", err.Error())
		os.Exit(1)
	}

	logger.Info("postgresql connection succeed")

	postgresqlRepo := postgresql.NewRepository(dbPool)

	_ = postgresqlRepo
}
