package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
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
	SentAt     time.Time `json:"sent_at"`
	ExternalID string    `json:"external_id"`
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
		return errors.Wrap(err, "marshaling cache data")
	}

	err = r.client.Set(ctx, key, jsonData, 24*time.Hour).Err()
	if err != nil {
		return errors.Wrap(err, "redis set")
	}

	return nil
}

func (r *Repository) GetSentMessage(ctx context.Context, id uuid.UUID) (string, error) {
	key := fmt.Sprintf("message:sent:%s", id.String())

	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}

	if err != nil {
		return "", errors.Wrap(err, "redis get")
	}

	var data CachedData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return "", errors.Wrap(err, "unmarshaling cache data")
	}

	return data.ExternalID, nil
}
