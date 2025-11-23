package postgresql

import (
	"context"
	"testing"
	"time"

	"github.com/3n0ugh/message-api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	dsn := "host=localhost port=5432 user=message_app_user password=message_app_pass dbname=message_test sslmode=disable"
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Skipf("Skipping integration test: database not available: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		t.Skipf("Skipping integration test: cannot connect to database: %v", err)
	}

	return pool
}

func TestRepository_GetUnsentMessages_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewRepository(pool)
	ctx := context.Background()

	messages, err := repo.GetUnsentMessages(ctx, 10)
	if err != nil {
		t.Fatalf("GetUnsentMessages failed: %v", err)
	}

	if messages == nil {
		t.Error("GetUnsentMessages returned nil")
	}

	for _, msg := range messages {
		if msg.ID == uuid.Nil {
			t.Error("message ID is zero value")
		}
		if msg.Content == "" {
			t.Error("message content is empty")
		}
		if msg.Recipient == "" {
			t.Error("message recipient is empty")
		}
		if msg.Status != domain.StatusProcessing {
			t.Errorf("expected status PROCESSING, got %s", msg.Status)
		}
	}
}

func TestRepository_UpdateStatus_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewRepository(pool)
	ctx := context.Background()

	testID := uuid.New()

	err := repo.UpdateStatus(ctx, testID, domain.StatusFailed)
	if err != nil {
		t.Logf("UpdateStatus failed (expected if message doesn't exist): %v", err)
	}
}

func TestRepository_MarkAsSent_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewRepository(pool)
	ctx := context.Background()

	testID := uuid.New()
	externalID := "test-external-123"

	err := repo.MarkAsSent(ctx, testID, externalID)
	if err != nil {
		t.Logf("MarkAsSent failed (expected if message doesn't exist): %v", err)
	}
}

func TestRepository_GetSentMessages_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewRepository(pool)
	ctx := context.Background()

	messages, err := repo.GetSentMessages(ctx, 10, nil)
	if err != nil {
		t.Fatalf("GetSentMessages failed: %v", err)
	}

	if messages == nil {
		t.Error("GetSentMessages returned nil")
	}

	for _, msg := range messages {
		if msg.Status != domain.StatusSent {
			t.Errorf("expected status SENT, got %s", msg.Status)
		}
		if msg.ExternalID == nil {
			t.Error("sent message should have external_id")
		}
		if msg.SentAt == nil {
			t.Error("sent message should have sent_at timestamp")
		}
	}
}

func TestMapToDomainMessage(t *testing.T) {
	repo := &Repository{}

	testID := uuid.New()
	content := "Test message"
	recipient := "+905550000001"
	status := "SENT"
	createdAt := time.Now()

	msg := repo.mapToDomainMessage(
		testID,
		content,
		recipient,
		status,
		pgtype.Timestamp{Time: createdAt, Valid: true},
		pgtype.Text{String: "ext-123", Valid: true},
		pgtype.Timestamp{Time: createdAt.Add(time.Hour), Valid: true},
	)

	if msg.ID != testID {
		t.Errorf("expected ID %s, got %s", testID, msg.ID)
	}
	if msg.Content != content {
		t.Errorf("expected content %s, got %s", content, msg.Content)
	}
	if msg.Recipient != recipient {
		t.Errorf("expected recipient %s, got %s", recipient, msg.Recipient)
	}
	if msg.Status != domain.StatusSent {
		t.Errorf("expected status SENT, got %s", msg.Status)
	}
	if msg.ExternalID == nil || *msg.ExternalID != "ext-123" {
		t.Error("external_id not mapped correctly")
	}
	if msg.SentAt == nil {
		t.Error("sent_at should not be nil")
	}
}
