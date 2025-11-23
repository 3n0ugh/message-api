package http

import (
	"strconv"
	"time"

	"github.com/3n0ugh/message-api/internal/service"
	"github.com/3n0ugh/message-api/internal/worker"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	scheduler *worker.Scheduler
	service   *service.SenderService
}

func NewHandler(scheduler *worker.Scheduler, svc *service.SenderService) *Handler {
	return &Handler{
		scheduler: scheduler,
		service:   svc,
	}
}

func (h *Handler) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	api.Post("/control/start", h.StartScheduler)
	api.Post("/control/stop", h.StopScheduler)
	api.Get("/messages/sent", h.ListSentMessages)
}

func (h *Handler) StartScheduler(c *fiber.Ctx) error {
	h.scheduler.Start(2 * time.Minute)
	return c.JSON(fiber.Map{"status": "Scheduler started"})
}

func (h *Handler) StopScheduler(c *fiber.Ctx) error {
	h.scheduler.Stop()
	return c.JSON(fiber.Map{"status": "Scheduler stopped"})
}

func (h *Handler) ListSentMessages(c *fiber.Ctx) error {
	limitStr := c.Query("limit", "10")
	offsetStr := c.Query("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	messages, err := h.service.GetSentMessages(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve sent messages",
		})
	}

	return c.JSON(fiber.Map{
		"messages": messages,
		"limit":    limit,
		"offset":   offset,
	})
}
