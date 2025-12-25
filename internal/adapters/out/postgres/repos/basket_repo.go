package postgres

import (
	"basket/internal/adapters/out/postgres/models"
	"context"

	"github.com/google/uuid"
)

type BasketRepository interface {
	Add(ctx context.Context, basket *models.Basket) error
	Get(ctx context.Context, basketID uuid.UUID) (*models.Basket, error)
	Update(ctx context.Context, basket *models.Basket) error
}
