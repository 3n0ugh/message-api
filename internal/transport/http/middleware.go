package http

import (
	"errors"
	"github.com/3n0ugh/message-api/internal/tools/logger"
	"github.com/3n0ugh/message-api/internal/tools/metrics"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

func NewLoggerMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		duration := time.Since(start)
		durationSeconds := duration.Seconds()

		code := c.Response().StatusCode()
		statusCode := strconv.Itoa(code)

		if err != nil {
			var e *fiber.Error
			if errors.As(err, &e) {
				code = e.Code
				statusCode = strconv.Itoa(e.Code)
			}
		}

		method := c.Method()

		path := c.Route().Path
		if path == "" {
			path = c.Path()
		}

		metrics.HTTPRequestDuration.WithLabelValues(method, path, statusCode).Observe(durationSeconds)
		metrics.HTTPRequestTotal.WithLabelValues(method, path, statusCode).Inc()

		msg := "HTTP Request"
		args := []any{
			"method", method,
			"path", path,
			"status", code,
			"latency", duration.String(),
			"ip", c.IP(),
		}

		if err != nil {
			args = append(args, "error", err.Error())
			if code >= 500 {
				logger.Error(msg, args...)
			} else {
				logger.Warn(msg, args...)
			}
		} else {
			logger.Info(msg, args...)
		}

		return err
	}
}
