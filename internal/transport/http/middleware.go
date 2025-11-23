package http

import (
	"errors"
	"time"

	"github.com/3n0ugh/message-api/internal/logger"
	"github.com/gofiber/fiber/v2"
)

func NewLoggerMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		duration := time.Since(start)

		code := c.Response().StatusCode()

		if err != nil {
			var e *fiber.Error
			if errors.As(err, &e) {
				code = e.Code
			}
		}

		msg := "HTTP Request"
		args := []any{
			"method", c.Method(),
			"path", c.Path(),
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
