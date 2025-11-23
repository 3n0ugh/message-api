package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/3n0ugh/message-api/internal/domain"
	"github.com/3n0ugh/message-api/internal/logger"
	"github.com/pkg/errors"
)

type WebhookResponse struct {
	Message   string `json:"message"`
	MessageID string `json:"messageId"`
}

type SenderService struct {
	repo       domain.MessageRepository
	cache      domain.MessageCacheRepository
	httpClient *http.Client
	webhookURL string
}

func NewSenderService(repo domain.MessageRepository, cache domain.MessageCacheRepository, webhookURL string) *SenderService {
	return &SenderService{
		repo:       repo,
		cache:      cache,
		webhookURL: webhookURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *SenderService) ProcessBatch(ctx context.Context) error {
	messages, err := s.repo.GetUnsentMessages(ctx, 2)
	if err != nil {
		return errors.Wrap(err, "failed to get unsent messages")
	}

	if len(messages) == 0 {
		return nil
	}

	logger.Info("Processing batch of messages", "count", len(messages))

	for _, msg := range messages {
		if err := s.validateMessage(msg); err != nil {
			logger.Error("Message validation failed", "id", msg.ID, "error", err)
			if updateErr := s.repo.UpdateStatus(ctx, msg.ID, domain.StatusFailed); updateErr != nil {
				logger.Error("Failed to update message status", "id", msg.ID, "error", updateErr)
			}
			continue
		}

		if err := s.sendOne(ctx, msg); err != nil {
			logger.Error("Failed to send message", "id", msg.ID, "error", err)
			if updateErr := s.repo.UpdateStatus(ctx, msg.ID, domain.StatusFailed); updateErr != nil {
				logger.Error("Failed to update message status", "id", msg.ID, "error", updateErr)
			}
		}
	}

	return nil
}

func (s *SenderService) validateMessage(msg domain.Message) error {
	if len(msg.Content) > domain.MaxMessageContentLength {
		return fmt.Errorf("message content exceeds maximum length of %d characters", domain.MaxMessageContentLength)
	}
	if msg.Recipient == "" {
		return fmt.Errorf("recipient is required")
	}
	return nil
}

func (s *SenderService) sendOne(ctx context.Context, msg domain.Message) error {
	payload := map[string]string{
		"to":      msg.Recipient,
		"content": msg.Content,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return errors.Wrap(err, "failed to marshal payload")
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.webhookURL, bytes.NewBuffer(data))
	if err != nil {
		return errors.Wrap(err, "failed to create request")
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-ins-auth-key", "INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return errors.Wrap(err, "failed to send request")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned unsuccessful response: %d", resp.StatusCode)
	}

	var res WebhookResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return errors.Wrap(err, "failed to decode response")
	}

	if err = s.repo.MarkAsSent(ctx, msg.ID, res.MessageID); err != nil {
		return errors.Wrap(err, "failed to mark message as sent")
	}

	logger.Info("Message sent successfully", "id", msg.ID, "external_id", res.MessageID)

	if err = s.cache.SaveSentMessage(ctx, msg.ID, res.MessageID); err != nil {
		logger.Error("Failed to cache message", "id", msg.ID, "error", err)
	} else {
		logger.Info("Message cached in Redis", "id", msg.ID)
	}

	return nil
}

func (s *SenderService) GetSentMessages(ctx context.Context, limit int, offset int) ([]domain.Message, error) {
	messages, err := s.repo.GetSentMessages(ctx, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get sent messages")
	}
	return messages, nil
}
