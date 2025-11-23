package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Repository struct {
	client *redis.Client
}

func NewRepository(addr string) *Repository {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	return &Repository{client: client}
}

type CachedData struct {
	ExternalID string    `json:"external_id"`
	SentAt     time.Time `json:"sent_at"`
}

func (r *Repository) Close() error {
	return r.client.Close()
}

func (r *Repository) SaveSentMessage(ctx context.Context, id uuid.UUID, externalID string) error {
	key := fmt.Sprintf("message:sent:%s", id.String())

	data := CachedData{
		ExternalID: externalID,
		SentAt:     time.Now(),
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal cache data: %w", err)
	}

	err = r.client.Set(ctx, key, jsonData, 24*time.Hour).Err()
	if err != nil {
		return fmt.Errorf("redis set error: %w", err)
	}

	return nil
}
