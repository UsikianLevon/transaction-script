package application

import (
	"basket/internal/adapters/out/postgres/models"
	"basket/internal/pkg/ddd"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// Yikes, lots of boilerplate to mock dependencies just to test 1 small piece of logic
// that could live inside the domain model

type mockBasketRepo struct {
	add    func(ctx context.Context, basket *models.Basket) error
	get    func(ctx context.Context, basketID uuid.UUID) (*models.Basket, error)
	update func(ctx context.Context, basket *models.Basket) error
}

func (m *mockBasketRepo) Add(ctx context.Context, basket *models.Basket) error {
	if m.add == nil {
		return nil
	}
	return m.add(ctx, basket)
}

func (m *mockBasketRepo) Get(ctx context.Context, basketID uuid.UUID) (*models.Basket, error) {
	if m.get == nil {
		return nil, nil
	}
	return m.get(ctx, basketID)
}

func (m *mockBasketRepo) Update(ctx context.Context, basket *models.Basket) error {
	if m.update == nil {
		return nil
	}
	return m.update(ctx, basket)
}

type mockGoodRepo struct{}

func (m *mockGoodRepo) Get(ctx context.Context, goodID uuid.UUID) (*models.Good, error) {
	return nil, nil
}

type mockDiscountClient struct {
	discount *models.Discount
}

func (m *mockDiscountClient) GetDiscount(ctx context.Context, basket *models.Basket) (*models.Discount, error) {
	return m.discount, nil
}

type mockBasketProducer struct{}

func (m *mockBasketProducer) Publish(event ddd.DomainEvent) error {
	return nil
}

func TestBasketServiceCalculateTotalCorrectly(t *testing.T) {
	ctx := context.Background()

	good := &models.Good{
		ID:          uuid.New(),
		Title:       "Bread",
		Description: "Fresh bread",
		Price:       100,
	}

	item := &models.Item{
		ID:          uuid.New(),
		GoodID:      good.GetId(),
		Title:       good.GetTitle(),
		Description: good.GetDescription(),
		Price:       good.GetPrice(),
		Quantity:    1,
	}

	basket := &models.Basket{
		ID:      uuid.New(),
		BuyerID: uuid.New(),
		Status:  models.StatusDraft,
		Items:   []*models.Item{item},
	}

	discount := &models.Discount{Value: 0.01}

	var captured *models.Basket

	basketRepo := &mockBasketRepo{
		get: func(ctx context.Context, basketID uuid.UUID) (*models.Basket, error) {
			return basket, nil
		},
		update: func(ctx context.Context, b *models.Basket) error {
			captured = b
			return nil
		},
	}

	discountClient := &mockDiscountClient{discount: discount}
	goodRepo := &mockGoodRepo{}
	producer := &mockBasketProducer{}

	// Act
	service, err := NewBasketService(basketRepo, goodRepo, discountClient, producer)
	require.NoError(t, err)

	// Assert
	err = service.Checkout(ctx, basket.ID)
	require.NoError(t, err)
	require.NotNil(t, captured)
	require.Equal(t, 99.0, captured.Total)
}
