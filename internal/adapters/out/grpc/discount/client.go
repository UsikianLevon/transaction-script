package discount

import (
	"basket/internal/adapters/out/postgres/models"
	"basket/internal/pkg/errs"
	"context"
)

type Client interface {
	GetDiscount(ctx context.Context, basket *models.Basket) (*models.Discount, error)
}

var _ Client = &client{}

type client struct{}

func NewDiscountClient() (Client, error) {
	return &client{}, nil
}

func (c *client) GetDiscount(_ context.Context, basket *models.Basket) (*models.Discount, error) {
	if basket == nil {
		return nil, errs.NewValueIsRequiredError("basket")
	}

	discount := &models.Discount{Value: 0}
	return discount, nil
}
