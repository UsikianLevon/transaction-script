package postgres

import (
	"basket/internal/adapters/out/postgres/models"
	"context"

	"github.com/google/uuid"
)

type GoodRepository interface {
	Get(ctx context.Context, goodID uuid.UUID) (*models.Good, error)
}
