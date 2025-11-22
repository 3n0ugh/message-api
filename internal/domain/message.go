package domain

import (
	"github.com/google/uuid"
	"time"
)

type MessageStatus string

const (
	Unsent     MessageStatus = "UNSENT"
	Processing MessageStatus = "PROCESSING"
	Sent       MessageStatus = "SENT"
	Failed     MessageStatus = "FAILED"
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
