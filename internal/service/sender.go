package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/3n0ugh/message-api/internal/domain"
	"github.com/3n0ugh/message-api/internal/logger"
	"github.com/3n0ugh/message-api/internal/metrics"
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
	start := time.Now()
	defer func() {
		metrics.BatchProcessingDuration.Observe(time.Since(start).Seconds())
	}()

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
			metrics.MessagesProcessedTotal.WithLabelValues("failed").Inc()
			metrics.MessagesFailedTotal.Inc()
			if updateErr := s.repo.UpdateStatusWithRetry(ctx, msg.ID, domain.StatusFailed); updateErr != nil {
				logger.Error("updating message status", "id", msg.ID, "error", updateErr)
			}
			continue
		}

		if err := s.sendOne(ctx, msg); err != nil {
			logger.Error("sending message", "id", msg.ID, "error", err)
			metrics.MessagesProcessedTotal.WithLabelValues("failed").Inc()
			metrics.MessagesFailedTotal.Inc()
			if updateErr := s.repo.UpdateStatusWithRetry(ctx, msg.ID, domain.StatusFailed); updateErr != nil {
				logger.Error("updating message status", "id", msg.ID, "error", updateErr)
			}
		} else {
			metrics.MessagesProcessedTotal.WithLabelValues("sent").Inc()
			metrics.MessagesSentTotal.Inc()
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
	cacheStart := time.Now()
	cachedExternalID, err := s.cache.GetSentMessage(ctx, msg.ID)
	metrics.RedisOperationDuration.WithLabelValues("get").Observe(time.Since(cacheStart).Seconds())
	if err != nil {
		logger.Error("checking cache", "id", msg.ID, "error", err)
		metrics.RedisOperationTotal.WithLabelValues("get", "error").Inc()
	} else {
		metrics.RedisOperationTotal.WithLabelValues("get", "success").Inc()
	}

	if cachedExternalID != "" {
		metrics.CacheHitTotal.Inc()
		logger.Info("Message already sent (found in cache), updating DB", "id", msg.ID, "external_id", cachedExternalID)
		if updateErr := s.repo.MarkAsSent(ctx, msg.ID, cachedExternalID); updateErr != nil {
			logger.Error("updating DB after cache hit", "id", msg.ID, "error", updateErr)
			return errors.Wrap(updateErr, "updating DB after cache hit")
		}
		return nil
	}

	metrics.CacheMissTotal.Inc()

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

	webhookStart := time.Now()
	resp, err := s.httpClient.Do(req)
	webhookDuration := time.Since(webhookStart).Seconds()
	if err != nil {
		metrics.WebhookRequestDuration.WithLabelValues("error").Observe(webhookDuration)
		metrics.WebhookRequestTotal.WithLabelValues("error").Inc()
		return errors.Wrap(err, "sending request")
	}
	defer resp.Body.Close()

	statusCode := strconv.Itoa(resp.StatusCode)
	metrics.WebhookRequestDuration.WithLabelValues(statusCode).Observe(webhookDuration)
	metrics.WebhookRequestTotal.WithLabelValues(statusCode).Inc()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New(fmt.Sprintf("webhook returned unsuccessful response: %d", resp.StatusCode))
	}

	var res WebhookResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return errors.Wrap(err, "decoding response")
	}

	cacheSaveStart := time.Now()
	if err = s.cache.SaveSentMessage(ctx, msg.ID, res.MessageID); err != nil {
		logger.Error("caching message", "id", msg.ID, "error", err)
		metrics.RedisOperationDuration.WithLabelValues("set").Observe(time.Since(cacheSaveStart).Seconds())
		metrics.RedisOperationTotal.WithLabelValues("set", "error").Inc()
	} else {
		logger.Info("Message cached in Redis", "id", msg.ID)
		metrics.RedisOperationDuration.WithLabelValues("set").Observe(time.Since(cacheSaveStart).Seconds())
		metrics.RedisOperationTotal.WithLabelValues("set", "success").Inc()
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
	count, err := s.repo.ResetStuckProcessingMessages(ctx)
	if err != nil {
		return errors.Wrap(err, "resetting stuck processing messages")
	}
	if count > 0 {
		metrics.StuckMessagesRecovered.Add(float64(count))
		logger.Info("Recovered stuck processing messages", "count", count)
	}
	return nil
}

func (s *SenderService) GetUnsentCount(ctx context.Context) (int64, error) {
	count, err := s.repo.CountUnsentMessages(ctx)
	if err != nil {
		return 0, errors.Wrap(err, "counting unsent messages")
	}
	return count, nil
}

func (s *SenderService) ProcessAllUnsent(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := s.ProcessBatch(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errors.Wrap(err, "processing batch during initial load")
		}

		count, err := s.GetUnsentCount(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errors.Wrap(err, "checking unsent count during initial load")
		}

		if count == 0 {
			logger.Info("All unsent messages processed during startup")
			return nil
		}
	}
}
