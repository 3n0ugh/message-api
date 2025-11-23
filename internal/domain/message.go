package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	MaxMessageContentLength = 160
)

type MessageStatus string

const (
	StatusUnsent     MessageStatus = "UNSENT"
	StatusProcessing MessageStatus = "PROCESSING"
	StatusSent       MessageStatus = "SENT"
	StatusFailed     MessageStatus = "FAILED"
)

type Message struct {
	ID         uuid.UUID     `json:"id"`
	Content    string        `json:"content"`
	Recipient  string        `json:"recipient"`
	Status     MessageStatus `json:"status"`
	ExternalID *string       `json:"external_id,omitempty"`
	SentAt     *time.Time    `json:"sent_at,omitempty"`
	CreatedAt  time.Time     `json:"created_at"`
}

type MessageRepository interface {
	GetUnsentMessages(ctx context.Context, limit int) ([]Message, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status MessageStatus) error
	UpdateStatusWithRetry(ctx context.Context, id uuid.UUID, status MessageStatus) error
	MarkAsSent(ctx context.Context, id uuid.UUID, externalID string) error
	GetSentMessages(ctx context.Context, limit int, cursor *time.Time) ([]Message, error)
	ResetStuckProcessingMessages(ctx context.Context) (int64, error)
	CountUnsentMessages(ctx context.Context) (int64, error)
}

type MessageCacheRepository interface {
	SaveSentMessage(ctx context.Context, id uuid.UUID, externalID string) error
	GetSentMessage(ctx context.Context, id uuid.UUID) (string, error)
}
