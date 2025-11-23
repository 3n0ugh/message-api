// @title           Message API
// @version         1.0
// @description     Automatic message sending system that sends 2 unsent messages every 2 minutes
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @schemes   http
package main

import (
	"context"
	"github.com/3n0ugh/message-api/internal/tools/config"
	"github.com/3n0ugh/message-api/internal/tools/logger"
	"os"
	"os/signal"
	"syscall"

	"log/slog"

	"github.com/3n0ugh/message-api/docs"
	"github.com/3n0ugh/message-api/internal/persistence/postgresql"
	"github.com/3n0ugh/message-api/internal/persistence/redis"
	"github.com/3n0ugh/message-api/internal/service"
	"github.com/3n0ugh/message-api/internal/transport/http"
	"github.com/3n0ugh/message-api/internal/worker"
	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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

	if err = dbPool.Ping(ctx); err != nil {
		logger.Error("postgresql ping", "error", err.Error())
		dbPool.Close()
		os.Exit(1)
	}

	defer dbPool.Close()

	logger.Info("postgresql connection succeed")

	redisRepo := redis.NewRepository(c.GetRedisAddr())
	defer redisRepo.Close()

	postgresqlRepo := postgresql.NewRepository(dbPool)

	svc := service.NewSenderService(postgresqlRepo, redisRepo, c.GetWebhookURL(), c.GetBatchSize())

	jobScheduler := worker.NewScheduler(svc)
	jobScheduler.Start(c.GetInterval())
	defer jobScheduler.Stop()

	app := fiber.New()
	app.Use(http.NewLoggerMiddleware())

	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/api/v1"
	docs.SwaggerInfo.Schemes = []string{"http"}

	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	httpHandler := http.NewHandler(jobScheduler, svc)
	httpHandler.RegisterRoutes(app)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err = app.Listen(":8080"); err != nil {
			logger.Error("fiber listen", "error", err.Error())
			quit <- os.Interrupt
		}
	}()

	logger.Info("application started", "port", 8080)

	<-quit
	logger.Info("shutting down application")

	jobScheduler.Stop()
	jobScheduler.Wait()

	if err = app.Shutdown(); err != nil {
		logger.Error("fiber shutdown", "error", err.Error())
	}

	logger.Info("application stopped")
}
