package domain

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"time"

	"github.com/google/uuid"
)

const (
	MaxMessageContentLength = 160
)

var (
	ErrorMaxMessageContentLength = errors.New(fmt.Sprintf("message content exceeds maximum length of %d characters", MaxMessageContentLength))
	ErrorRequiredRecipient       = errors.New("recipient is required")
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

func (m *Message) Validate() error {
	if len(m.Content) > MaxMessageContentLength {
		return ErrorMaxMessageContentLength
	}

	if m.Recipient == "" {
		return ErrorRequiredRecipient
	}

	return nil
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
