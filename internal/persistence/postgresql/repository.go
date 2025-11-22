package postgresql

import (
	"context"

	"github.com/pkg/errors"

	"github.com/jackc/pgx/v5/pgxpool"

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
		return nil, errors.Wrap(err, "Repository.GetUnsentMessage")
	}

	msgs := make([]domain.Message, len(rows))
	for i, row := range rows {
		msgs[i] = domain.Message{
			ID:        row.ID,
			Content:   row.Content,
			Recipient: row.Recipient,
			Status:    domain.MessageStatus(row.Status),
			CreatedAt: row.CreatedAt.Time,
		}
	}
	return msgs, nil
}
