package postgresql

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"

	"github.com/3n0ugh/message-api/internal/domain"
	"github.com/3n0ugh/message-api/internal/persistence/postgresql/sqlc"
)

type Repository struct {
	q *sqlc.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		q: sqlc.New(pool),
	}
}

func (r *Repository) GetUnsentMessages(ctx context.Context, limit int32) ([]domain.Message, error) {
	rows, err := r.q.GetUnsentMessages(ctx, limit)
	if err != nil {
		return nil, errors.Wrap(err, "Repository.GetUnsentMessages")
	}

	msgs := make([]domain.Message, len(rows))
	for i, row := range rows {
		msgs[i] = r.mapRowToMessage(row)
	}

	return msgs, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.MessageStatus) error {
	arg := sqlc.UpdateStatusParams{
		ID:     id,
		Status: string(status),
	}

	err := r.q.UpdateStatus(ctx, arg)
	if err != nil {
		return errors.Wrap(err, "Repository.UpdateStatus")
	}

	return nil
}

func (r *Repository) UpdateStatusWithRetry(ctx context.Context, id uuid.UUID, status domain.MessageStatus) error {
	arg := sqlc.UpdateStatusWithRetryParams{
		ID:     id,
		Status: string(status),
	}

	err := r.q.UpdateStatusWithRetry(ctx, arg)
	if err != nil {
		return errors.Wrap(err, "Repository.UpdateStatusWithRetry")
	}

	return nil
}

func (r *Repository) MarkAsSent(ctx context.Context, id uuid.UUID, externalID string) error {
	arg := sqlc.MarkAsSentParams{
		ID:         id,
		ExternalID: pgtype.Text{String: externalID, Valid: true},
	}

	err := r.q.MarkAsSent(ctx, arg)
	if err != nil {
		return errors.Wrap(err, "Repository.MarkAsSent")
	}

	return nil
}

func (r *Repository) GetSentMessages(ctx context.Context, limit int32, cursor *time.Time) ([]domain.Message, error) {
	var cursorValue pgtype.Timestamp
	if cursor != nil {
		cursorValue = pgtype.Timestamp{Time: *cursor, Valid: true}
	}

	arg := sqlc.GetSentMessagesWithCursorParams{
		Limit:  limit,
		Cursor: cursorValue,
	}

	rows, err := r.q.GetSentMessagesWithCursor(ctx, arg)
	if err != nil {
		return nil, errors.Wrap(err, "Repository.GetSentMessages")
	}

	msgs := make([]domain.Message, len(rows))
	for i, row := range rows {
		msgs[i] = r.mapSentRowToMessageWithCursor(row)
	}

	return msgs, nil
}

func (r *Repository) ResetStuckProcessingMessages(ctx context.Context) (int64, error) {
	count, err := r.q.ResetStuckProcessingMessages(ctx)
	if err != nil {
		return 0, errors.Wrap(err, "Repository.ResetStuckProcessingMessages")
	}

	return count, nil
}

func (r *Repository) CountUnsentMessages(ctx context.Context) (int64, error) {
	count, err := r.q.CountUnsentMessages(ctx)
	if err != nil {
		return 0, errors.Wrap(err, "Repository.CountUnsentMessages")
	}

	return count, nil
}

func (r *Repository) mapRowToMessage(row sqlc.GetUnsentMessagesRow) domain.Message {
	return r.mapToDomainMessage(row.ID, row.Content, row.Recipient, row.Status, row.CreatedAt, row.ExternalID, row.SentAt)
}

func (r *Repository) mapSentRowToMessageWithCursor(row sqlc.GetSentMessagesWithCursorRow) domain.Message {
	return r.mapToDomainMessage(row.ID, row.Content, row.Recipient, row.Status, row.CreatedAt, row.ExternalID, row.SentAt)
}

func (r *Repository) mapToDomainMessage(
	id uuid.UUID,
	content string,
	recipient string,
	status string,
	createdAt pgtype.Timestamp,
	externalID pgtype.Text,
	sentAt pgtype.Timestamp,
) domain.Message {
	msg := domain.Message{
		ID:        id,
		Content:   content,
		Recipient: recipient,
		Status:    domain.MessageStatus(status),
		CreatedAt: createdAt.Time,
	}

	if externalID.Valid {
		msg.ExternalID = &externalID.String
	}

	if sentAt.Valid {
		msg.SentAt = &sentAt.Time
	}

	return msg
}
