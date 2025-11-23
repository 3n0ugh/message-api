package http

import (
	"github.com/3n0ugh/message-api/internal/tools/logger"
	"strconv"
	"time"

	"github.com/3n0ugh/message-api/internal/domain"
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

// @Summary      Start message scheduler.
// @Description  Starts the automatic message sending scheduler.
// @Tags         control
// @Accept       json
// @Produce      json
// @Success      200  {object}  Response
// @Router       /control/start [post]
func (h *Handler) StartScheduler(c *fiber.Ctx) error {
	h.scheduler.Start(2 * time.Minute)
	return c.JSON(Response{Status: "Scheduler started"})
}

// @Summary      Stop message scheduler.
// @Description  Stops the automatic message sending scheduler.
// @Tags         control
// @Accept       json
// @Produce      json
// @Success      200  {object}  Response
// @Router       /control/stop [post]
func (h *Handler) StopScheduler(c *fiber.Ctx) error {
	h.scheduler.Stop()
	return c.JSON(Response{Status: "Scheduler stopped"})
}

// @Summary      List sent messages.
// @Description  Retrieves a paginated list of messages that have been sent using cursor-based pagination.
// @Tags         messages
// @Accept       json
// @Produce      json
// @Param        limit   query     int     false  "Number of messages to return (1-100, default: 10)"  default(10)
// @Param        cursor  query     string  false  "Cursor for pagination (ISO 8601 timestamp from previous response)"
// @Success      200     {object}  ListSentMessagesResponse
// @Failure      500     {object}  ErrorResponse
// @Router       /messages/sent [get]
func (h *Handler) ListSentMessages(c *fiber.Ctx) error {
	limitStr := c.Query("limit", "10")
	cursorStr := c.Query("cursor", "")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	var cursor *time.Time

	if cursorStr != "" {
		parsedCursor, err := time.Parse(time.RFC3339, cursorStr)
		if err == nil {
			cursor = &parsedCursor
		}
	}

	messages, err := h.service.GetSentMessages(c.Context(), limit, cursor)
	if err != nil {
		logger.Error("Retrieving sent messages", "error", err.Error())

		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Error: "Retrieving sent messages",
		})
	}

	var nextCursor *string

	if len(messages) > 0 && len(messages) == limit {
		lastMessage := messages[len(messages)-1]
		if lastMessage.SentAt != nil {
			cursorValue := lastMessage.SentAt.Format(time.RFC3339)
			nextCursor = &cursorValue
		}
	}

	response := ListSentMessagesResponse{
		Messages:   mapDomainMessagesToResponse(messages),
		Limit:      limit,
		NextCursor: nextCursor,
	}

	return c.JSON(response)
}

func mapDomainMessagesToResponse(messages []domain.Message) []MessageResponse {
	result := make([]MessageResponse, len(messages))
	for i, msg := range messages {
		result[i] = mapDomainMessageToResponse(msg)
	}

	return result
}

func mapDomainMessageToResponse(msg domain.Message) MessageResponse {
	response := MessageResponse{
		ID:        msg.ID.String(),
		Content:   msg.Content,
		Recipient: msg.Recipient,
		Status:    string(msg.Status),
		CreatedAt: msg.CreatedAt.Format(time.RFC3339),
	}

	if msg.ExternalID != nil {
		response.ExternalID = msg.ExternalID
	}

	if msg.SentAt != nil {
		sentAtStr := msg.SentAt.Format(time.RFC3339)
		response.SentAt = &sentAtStr
	}

	return response
}
