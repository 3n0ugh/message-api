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
	batchSize  int
}

func NewSenderService(repo domain.MessageRepository, cache domain.MessageCacheRepository, webhookURL string, batchSize int) *SenderService {
	return &SenderService{
		repo:       repo,
		cache:      cache,
		webhookURL: webhookURL,
		batchSize:  batchSize,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *SenderService) ProcessBatch(ctx context.Context) error {
	messages, err := s.repo.GetUnsentMessages(ctx, s.batchSize)
	if err != nil {
		return errors.Wrap(err, "getting unsent messages")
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
		return errors.New(fmt.Sprintf("message content exceeds maximum length of %d characters", domain.MaxMessageContentLength))
	}
	if msg.Recipient == "" {
		return errors.New("recipient is required")
	}
	return nil
}

func (s *SenderService) sendOne(ctx context.Context, msg domain.Message) error {
	cachedExternalID, err := s.cache.GetSentMessage(ctx, msg.ID)
	if err != nil {
		logger.Error("checking cache", "id", msg.ID, "error", err)
	}

	if cachedExternalID != "" {
		logger.Info("Message already sent (found in cache), updating DB", "id", msg.ID, "external_id", cachedExternalID)
		if updateErr := s.repo.MarkAsSent(ctx, msg.ID, cachedExternalID); updateErr != nil {
			logger.Error("updating DB after cache hit", "id", msg.ID, "error", updateErr)
			return errors.Wrap(updateErr, "updating DB after cache hit")
		}
		return nil
	}

	payload := map[string]string{
		"to":      msg.Recipient,
		"content": msg.Content,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return errors.Wrap(err, "marshaling payload")
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.webhookURL, bytes.NewBuffer(data))
	if err != nil {
		return errors.Wrap(err, "creating request")
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-ins-auth-key", "INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return errors.Wrap(err, "sending request")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New(fmt.Sprintf("webhook returned unsuccessful response: %d", resp.StatusCode))
	}

	var res WebhookResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return errors.Wrap(err, "decoding response")
	}

	if err = s.cache.SaveSentMessage(ctx, msg.ID, res.MessageID); err != nil {
		logger.Error("caching message", "id", msg.ID, "error", err)
	} else {
		logger.Info("Message cached in Redis", "id", msg.ID)
	}

	if err = s.repo.MarkAsSent(ctx, msg.ID, res.MessageID); err != nil {
		logger.Error("marking message as sent in DB", "id", msg.ID, "external_id", res.MessageID, "error", err)
		return errors.Wrap(err, "marking message as sent")
	}

	logger.Info("Message sent successfully", "id", msg.ID, "external_id", res.MessageID)

	return nil
}

func (s *SenderService) GetSentMessages(ctx context.Context, limit int, cursor *time.Time) ([]domain.Message, error) {
	messages, err := s.repo.GetSentMessages(ctx, limit, cursor)
	if err != nil {
		return nil, errors.Wrap(err, "getting sent messages")
	}
	return messages, nil
}

func (s *SenderService) RecoverStuckMessages(ctx context.Context) error {
	if err := s.repo.ResetStuckProcessingMessages(ctx); err != nil {
		return errors.Wrap(err, "resetting stuck processing messages")
	}
	logger.Info("Recovered stuck processing messages")
	return nil
}
