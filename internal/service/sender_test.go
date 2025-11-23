package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/3n0ugh/message-api/internal/domain"
	"github.com/google/uuid"
)

type mockMessageRepository struct {
	messages           []domain.Message
	getUnsentError     error
	updateStatusError  error
	markAsSentError    error
	getSentMessages    []domain.Message
	getSentError       error
	updateStatusCalled bool
	markAsSentCalled   bool
}

func (m *mockMessageRepository) GetUnsentMessages(ctx context.Context, limit int) ([]domain.Message, error) {
	if m.getUnsentError != nil {
		return nil, m.getUnsentError
	}
	return m.messages, nil
}

func (m *mockMessageRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.MessageStatus) error {
	m.updateStatusCalled = true
	return m.updateStatusError
}

func (m *mockMessageRepository) UpdateStatusWithRetry(ctx context.Context, id uuid.UUID, status domain.MessageStatus) error {
	m.updateStatusCalled = true
	return m.updateStatusError
}

func (m *mockMessageRepository) MarkAsSent(ctx context.Context, id uuid.UUID, externalID string) error {
	m.markAsSentCalled = true
	return m.markAsSentError
}

func (m *mockMessageRepository) GetSentMessages(ctx context.Context, limit int, cursor *time.Time) ([]domain.Message, error) {
	if m.getSentError != nil {
		return nil, m.getSentError
	}
	return m.getSentMessages, nil
}

func (m *mockMessageRepository) ResetStuckProcessingMessages(ctx context.Context) (int64, error) {
	return 0, nil
}

func (m *mockMessageRepository) CountUnsentMessages(ctx context.Context) (int64, error) {
	return 0, nil
}

type mockMessageCacheRepository struct {
	saveError      error
	getSentMessage string
	getError       error
}

func (m *mockMessageCacheRepository) SaveSentMessage(ctx context.Context, id uuid.UUID, externalID string) error {
	return m.saveError
}

func (m *mockMessageCacheRepository) GetSentMessage(ctx context.Context, id uuid.UUID) (string, error) {
	if m.getError != nil {
		return "", m.getError
	}
	return m.getSentMessage, nil
}

func TestSenderService_ProcessBatch(t *testing.T) {
	tests := []struct {
		name           string
		repo           *mockMessageRepository
		cache          *mockMessageCacheRepository
		webhookURL     string
		expectedError  bool
		validateResult func(*testing.T, *mockMessageRepository, *mockMessageCacheRepository)
	}{
		{
			name: "successful batch processing",
			repo: &mockMessageRepository{
				messages: []domain.Message{
					{
						ID:        uuid.New(),
						Content:   "Test message 1",
						Recipient: "+905550000001",
						Status:    domain.StatusUnsent,
					},
					{
						ID:        uuid.New(),
						Content:   "Test message 2",
						Recipient: "+905550000002",
						Status:    domain.StatusUnsent,
					},
				},
			},
			cache:      &mockMessageCacheRepository{},
			webhookURL: "", // Will be set to test server URL
			validateResult: func(t *testing.T, repo *mockMessageRepository, cache *mockMessageCacheRepository) {
				if !repo.markAsSentCalled {
					t.Error("MarkAsSent should have been called")
				}
			},
		},
		{
			name: "no messages to process",
			repo: &mockMessageRepository{
				messages: []domain.Message{},
			},
			cache:         &mockMessageCacheRepository{},
			webhookURL:    "https://webhook.site/test",
			expectedError: false,
		},
		{
			name: "repository error",
			repo: &mockMessageRepository{
				getUnsentError: errors.New("database"),
			},
			cache:         &mockMessageCacheRepository{},
			webhookURL:    "https://webhook.site/test",
			expectedError: true,
		},
		{
			name: "message validation fails - content too long",
			repo: &mockMessageRepository{
				messages: []domain.Message{
					{
						ID:        uuid.New(),
						Content:   string(make([]byte, domain.MaxMessageContentLength+1)),
						Recipient: "+905550000001",
						Status:    domain.StatusUnsent,
					},
				},
			},
			cache:      &mockMessageCacheRepository{},
			webhookURL: "https://webhook.site/test",
			validateResult: func(t *testing.T, repo *mockMessageRepository, cache *mockMessageCacheRepository) {
				if !repo.updateStatusCalled {
					t.Error("UpdateStatus should have been called for invalid message")
				}
			},
		},
		{
			name: "message validation fails - empty recipient",
			repo: &mockMessageRepository{
				messages: []domain.Message{
					{
						ID:        uuid.New(),
						Content:   "Test message",
						Recipient: "",
						Status:    domain.StatusUnsent,
					},
				},
			},
			cache:      &mockMessageCacheRepository{},
			webhookURL: "https://webhook.site/test",
			validateResult: func(t *testing.T, repo *mockMessageRepository, cache *mockMessageCacheRepository) {
				if !repo.updateStatusCalled {
					t.Error("UpdateStatus should have been called for invalid message")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			webhookURL := tt.webhookURL
			if webhookURL == "" {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					response := WebhookResponse{
						Message:   "Success",
						MessageID: "test-message-id-" + uuid.New().String(),
					}
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(response)
				}))
				defer server.Close()
				webhookURL = server.URL
			}

			svc := NewSenderService(tt.repo, tt.cache, webhookURL, 2)
			err := svc.ProcessBatch(context.Background())

			if tt.expectedError && err == nil {
				t.Error("expected error but got none")
			}
			if !tt.expectedError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if tt.validateResult != nil {
				tt.validateResult(t, tt.repo, tt.cache)
			}
		})
	}
}

func TestSenderService_validateMessage(t *testing.T) {
	tests := []struct {
		name          string
		message       domain.Message
		expectedError bool
	}{
		{
			name: "valid message",
			message: domain.Message{
				Content:   "Valid message",
				Recipient: "+905550000001",
			},
			expectedError: false,
		},
		{
			name: "content too long",
			message: domain.Message{
				Content:   string(make([]byte, domain.MaxMessageContentLength+1)),
				Recipient: "+905550000001",
			},
			expectedError: true,
		},
		{
			name: "empty recipient",
			message: domain.Message{
				Content:   "Valid content",
				Recipient: "",
			},
			expectedError: true,
		},
		{
			name: "content at max length",
			message: domain.Message{
				Content:   string(make([]byte, domain.MaxMessageContentLength)),
				Recipient: "+905550000001",
			},
			expectedError: false,
		},
	}

	svc := &SenderService{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.validateMessage(tt.message)
			if tt.expectedError && err == nil {
				t.Error("expected error but got none")
			}
			if !tt.expectedError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestSenderService_GetSentMessages(t *testing.T) {
	tests := []struct {
		name          string
		repo          *mockMessageRepository
		limit         int
		cursor        *time.Time
		expectedError bool
	}{
		{
			name: "successful retrieval without cursor",
			repo: &mockMessageRepository{
				getSentMessages: []domain.Message{
					{
						ID:        uuid.New(),
						Content:   "Sent message",
						Recipient: "+905550000001",
						Status:    domain.StatusSent,
					},
				},
			},
			limit:         10,
			cursor:        nil,
			expectedError: false,
		},
		{
			name: "successful retrieval with cursor",
			repo: &mockMessageRepository{
				getSentMessages: []domain.Message{
					{
						ID:        uuid.New(),
						Content:   "Sent message",
						Recipient: "+905550000001",
						Status:    domain.StatusSent,
					},
				},
			},
			limit:         10,
			cursor:        func() *time.Time { t := time.Now(); return &t }(),
			expectedError: false,
		},
		{
			name: "repository error",
			repo: &mockMessageRepository{
				getSentError: errors.New("database"),
			},
			limit:         10,
			cursor:        nil,
			expectedError: true,
		},
	}

	svc := &SenderService{repo: &mockMessageRepository{}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc.repo = tt.repo
			_, err := svc.GetSentMessages(context.Background(), tt.limit, tt.cursor)

			if tt.expectedError && err == nil {
				t.Error("expected error but got none")
			}
			if !tt.expectedError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestNewSenderService(t *testing.T) {
	repo := &mockMessageRepository{}
	cache := &mockMessageCacheRepository{}
	webhookURL := "https://webhook.site/test"
	batchSize := 2

	svc := NewSenderService(repo, cache, webhookURL, batchSize)

	if svc == nil {
		t.Fatal("NewSenderService returned nil")
	}
	if svc.repo != repo {
		t.Error("repository not set correctly")
	}
	if svc.cache != cache {
		t.Error("cache not set correctly")
	}
	if svc.webhookURL != webhookURL {
		t.Error("webhookURL not set correctly")
	}
	if svc.httpClient == nil {
		t.Error("httpClient not initialized")
	}
	if svc.httpClient.Timeout != 10*time.Second {
		t.Error("httpClient timeout not set correctly")
	}
}
