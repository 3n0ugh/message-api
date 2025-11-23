package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/3n0ugh/message-api/internal/domain"
	"github.com/3n0ugh/message-api/internal/service"
	"github.com/3n0ugh/message-api/internal/worker"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type mockMessageRepo struct {
	getError     error
	sentMessages []domain.Message
}

func (m *mockMessageRepo) GetUnsentMessages(ctx context.Context, limit int32) ([]domain.Message, error) {
	return nil, nil
}

func (m *mockMessageRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.MessageStatus) error {
	return nil
}

func (m *mockMessageRepo) UpdateStatusWithRetry(ctx context.Context, id uuid.UUID, status domain.MessageStatus) error {
	return nil
}

func (m *mockMessageRepo) MarkAsSent(ctx context.Context, id uuid.UUID, externalID string) error {
	return nil
}

func (m *mockMessageRepo) GetSentMessages(ctx context.Context, limit int32, cursor *time.Time) ([]domain.Message, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	return m.sentMessages, nil
}

func (m *mockMessageRepo) ResetStuckProcessingMessages(ctx context.Context) (int64, error) {
	return 0, nil
}

func (m *mockMessageRepo) CountUnsentMessages(ctx context.Context) (int64, error) {
	return 0, nil
}

type mockCacheRepo struct{}

func (m *mockCacheRepo) SaveSentMessage(ctx context.Context, id uuid.UUID, externalID string) error {
	return nil
}

func (m *mockCacheRepo) GetSentMessage(ctx context.Context, id uuid.UUID) (string, error) {
	return "", nil
}

func TestHandler_StartScheduler(t *testing.T) {
	app := fiber.New()
	repo := &mockMessageRepo{}
	cache := &mockCacheRepo{}
	svc := service.NewSenderService(repo, cache, "https://webhook.site/test", 2)
	scheduler := worker.NewScheduler(svc)
	handler := NewHandler(scheduler, svc)

	app.Post("/control/start", handler.StartScheduler)

	req := httptest.NewRequest("POST", "/control/start", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var response Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Status != "Scheduler started" {
		t.Errorf("expected status 'Scheduler started', got '%s'", response.Status)
	}
}

func TestHandler_StopScheduler(t *testing.T) {
	app := fiber.New()
	repo := &mockMessageRepo{}
	cache := &mockCacheRepo{}
	svc := service.NewSenderService(repo, cache, "https://webhook.site/test", 2)
	scheduler := worker.NewScheduler(svc)
	handler := NewHandler(scheduler, svc)

	app.Post("/control/stop", handler.StopScheduler)

	req := httptest.NewRequest("POST", "/control/stop", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	var response Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Status != "Scheduler stopped" {
		t.Errorf("expected status 'Scheduler stopped', got '%s'", response.Status)
	}
}

func TestHandler_ListSentMessages(t *testing.T) {
	tests := []struct {
		repo           *mockMessageRepo
		validateResult func(*testing.T, *http.Response)
		name           string
		queryParams    string
		expectedStatus int
	}{
		{
			name:        "successful retrieval",
			queryParams: "?limit=10",
			repo: &mockMessageRepo{
				sentMessages: []domain.Message{
					{
						ID:        uuid.New(),
						Content:   "Test message",
						Recipient: "+905550000001",
						Status:    domain.StatusSent,
					},
				},
			},
			expectedStatus: http.StatusOK,
			validateResult: func(t *testing.T, resp *http.Response) {
				var result ListSentMessagesResponse
				if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if len(result.Messages) != 1 {
					t.Errorf("expected 1 message, got %d", len(result.Messages))
				}
				if result.Limit != 10 {
					t.Errorf("expected limit 10, got %d", result.Limit)
				}
			},
		},
		{
			name:        "default pagination",
			queryParams: "",
			repo: &mockMessageRepo{
				sentMessages: []domain.Message{},
			},
			expectedStatus: http.StatusOK,
			validateResult: func(t *testing.T, resp *http.Response) {
				var result ListSentMessagesResponse
				if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if result.Limit != 10 {
					t.Errorf("expected default limit 10, got %d", result.Limit)
				}
			},
		},
		{
			name:        "invalid limit",
			queryParams: "?limit=invalid",
			repo: &mockMessageRepo{
				sentMessages: []domain.Message{},
			},
			expectedStatus: http.StatusOK,
			validateResult: func(t *testing.T, resp *http.Response) {
				var result ListSentMessagesResponse
				if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if result.Limit != 10 {
					t.Errorf("expected default limit 10 for invalid input, got %d", result.Limit)
				}
			},
		},
		{
			name:        "service error",
			queryParams: "?limit=10",
			repo: &mockMessageRepo{
				getError: errors.New("database"),
			},
			expectedStatus: http.StatusInternalServerError,
			validateResult: func(t *testing.T, resp *http.Response) {
				var result ErrorResponse
				if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
					t.Fatalf("failed to decode error response: %v", err)
				}
				if result.Error == "" {
					t.Error("expected error message in response")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			cache := &mockCacheRepo{}
			svc := service.NewSenderService(tt.repo, cache, "https://webhook.site/test", 2)
			scheduler := worker.NewScheduler(svc)
			handler := NewHandler(scheduler, svc)

			app.Get("/messages/sent", handler.ListSentMessages)

			req := httptest.NewRequest("GET", "/messages/sent"+tt.queryParams, nil)
			resp, err := app.Test(req)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}

			if tt.validateResult != nil {
				tt.validateResult(t, resp)
			}
		})
	}
}

func TestMapDomainMessageToResponse(t *testing.T) {
	msgID := uuid.New()
	externalID := "ext-123"
	sentAt := time.Now()
	createdAt := time.Now()

	msg := domain.Message{
		ID:         msgID,
		Content:    "Test message",
		Recipient:  "+905550000001",
		Status:     domain.StatusSent,
		ExternalID: &externalID,
		SentAt:     &sentAt,
		CreatedAt:  createdAt,
	}

	response := mapDomainMessageToResponse(msg)

	if response.ID != msgID.String() {
		t.Errorf("expected ID %s, got %s", msgID.String(), response.ID)
	}
	if response.Content != msg.Content {
		t.Errorf("expected Content %s, got %s", msg.Content, response.Content)
	}
	if response.Recipient != msg.Recipient {
		t.Errorf("expected Recipient %s, got %s", msg.Recipient, response.Recipient)
	}
	if response.Status != string(msg.Status) {
		t.Errorf("expected Status %s, got %s", msg.Status, response.Status)
	}
	if response.ExternalID == nil || *response.ExternalID != externalID {
		t.Error("ExternalID not mapped correctly")
	}
	if response.SentAt == nil {
		t.Error("SentAt should not be nil")
	}
}

func TestMapDomainMessagesToResponse(t *testing.T) {
	messages := []domain.Message{
		{
			ID:        uuid.New(),
			Content:   "Message 1",
			Recipient: "+905550000001",
			Status:    domain.StatusSent,
		},
		{
			ID:        uuid.New(),
			Content:   "Message 2",
			Recipient: "+905550000002",
			Status:    domain.StatusSent,
		},
	}

	responses := mapDomainMessagesToResponse(messages)

	if len(responses) != len(messages) {
		t.Errorf("expected %d responses, got %d", len(messages), len(responses))
	}
}
