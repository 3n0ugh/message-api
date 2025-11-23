package postgresql

import (
	"context"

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

func (r *Repository) GetUnsentMessages(ctx context.Context, limit int) ([]domain.Message, error) {
	rows, err := r.q.GetUnsentMessages(ctx, int32(limit))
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

func (r *Repository) GetSentMessages(ctx context.Context, limit int, offset int) ([]domain.Message, error) {
	arg := sqlc.GetSentMessagesParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	}
	rows, err := r.q.GetSentMessages(ctx, arg)
	if err != nil {
		return nil, errors.Wrap(err, "Repository.GetSentMessages")
	}

	msgs := make([]domain.Message, len(rows))
	for i, row := range rows {
		msgs[i] = r.mapSentRowToMessage(row)
	}
	return msgs, nil
}

func (r *Repository) mapRowToMessage(row sqlc.GetUnsentMessagesRow) domain.Message {
	msg := domain.Message{
		ID:        row.ID,
		Content:   row.Content,
		Recipient: row.Recipient,
		Status:    domain.MessageStatus(row.Status),
		CreatedAt: row.CreatedAt.Time,
	}

	if row.ExternalID.Valid {
		msg.ExternalID = &row.ExternalID.String
	}

	if row.SentAt.Valid {
		msg.SentAt = &row.SentAt.Time
	}

	return msg
}

func (r *Repository) mapSentRowToMessage(row sqlc.GetSentMessagesRow) domain.Message {
	msg := domain.Message{
		ID:        row.ID,
		Content:   row.Content,
		Recipient: row.Recipient,
		Status:    domain.MessageStatus(row.Status),
		CreatedAt: row.CreatedAt.Time,
	}

	if row.ExternalID.Valid {
		msg.ExternalID = &row.ExternalID.String
	}

	if row.SentAt.Valid {
		msg.SentAt = &row.SentAt.Time
	}

	return msg
}
