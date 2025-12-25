package application

import (
	"basket/internal/adapters/out/grpc/discount"
	"basket/internal/adapters/out/kafka"
	"basket/internal/adapters/out/postgres/models"
	postgres "basket/internal/adapters/out/postgres/repos"
	"basket/internal/pkg/errs"
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	BasketHasAlreadyBeenIssuedError = errors.New("basket has already been issued")
	ItemsSHouldNotBeEmptyError      = errors.New("items should not be empty")
)

type BasketService interface {
	CreateBasket(ctx context.Context, buyerId uuid.UUID) (uuid.UUID, error)
	GetBasket(ctx context.Context, basketId uuid.UUID) (*models.Basket, error)
	ChangeItems(ctx context.Context, basketId uuid.UUID, goodId uuid.UUID, quantity int) error
	Checkout(ctx context.Context, basketId uuid.UUID) error
}

var _ BasketService = &basketService{}

type basketService struct {
	basketRepo              postgres.BasketRepository
	goodsRepo               postgres.GoodRepository
	discountClient          discount.Client
	basketConfirmedProducer kafka.BasketProducer
}

func NewBasketService(basketRepo postgres.BasketRepository, goodsRepo postgres.GoodRepository, discountClient discount.Client, basketConfirmedProducer kafka.BasketProducer) (BasketService, error) {
	return &basketService{
		basketRepo:              basketRepo,
		goodsRepo:               goodsRepo,
		discountClient:          discountClient,
		basketConfirmedProducer: basketConfirmedProducer,
	}, nil
}

func (s *basketService) CreateBasket(ctx context.Context, buyerId uuid.UUID) (uuid.UUID, error) {
	// Transaction Script forces the method to handle both the DTO creation and the persistence call.
	basket := &models.Basket{
		ID:      uuid.New(),
		BuyerID: buyerId,
		Items:   []*models.Item{},
		Status:  models.StatusDraft,
	}

	err := s.basketRepo.Add(ctx, basket)
	if err != nil {
		return uuid.Nil, err
	}

	return basket.ID, nil
}

func (s *basketService) GetBasket(ctx context.Context, basketId uuid.UUID) (*models.Basket, error) {
	basket, err := s.basketRepo.Get(ctx, basketId)
	if err != nil {
		return nil, err
	}

	return basket, nil
}

func (s *basketService) ChangeItems(ctx context.Context, basketId uuid.UUID, goodId uuid.UUID, quantity int) error {
	// This method interleaves repository access, validation, and basket mutation logic, which makes the script hard to read and test.
	// Any new rule (e.g., max quantity, recalculating totals elsewhere) would have to be shoehorned into this already long procedure.
	good, err := s.goodsRepo.Get(ctx, goodId)
	if err != nil {
		return err
	}

	basket, basketErr := s.basketRepo.Get(ctx, basketId)
	if basketErr != nil {
		return basketErr
	}

	if basket.Status == models.StatusConfirmed {
		return BasketHasAlreadyBeenIssuedError
	}

	if good == nil {
		return errs.NewValueIsRequiredError("good")
	}

	if quantity < 0 {
		return errs.NewValueIsInvalidError("quantity")
	}

	item, _, err := s.findItemByGoodId(basket, good.ID)
	if err != nil {
		return err
	}

	if item != nil {
		if quantity == 0 {
			_, index, err := s.findItemByGoodId(basket, good.ID)
			if err != nil {
				return err
			}
			basket.Items = append(basket.Items[:index], basket.Items[index+1:]...)
			return nil
		} else {
			item.Quantity = quantity
			item.Price = good.Price * float64(quantity)
		}
	} else {
		item := &models.Item{
			ID:          uuid.New(),
			GoodID:      good.GetId(),
			Title:       good.GetTitle(),
			Description: good.GetDescription(),
			Price:       good.GetPrice() * float64(quantity),
			Quantity:    quantity,
		}
		basket.Items = append(basket.Items, item)
	}

	basket.Total = s.getTotal(basket)

	err = s.basketRepo.Update(ctx, basket)
	if err != nil {
		return err
	}

	return nil
}

func (s *basketService) Checkout(ctx context.Context, basketId uuid.UUID) error {
	// Checkout mixes discounts, totals, status checks, and event publishing into a single procedural script, which hinders reuse and testing.
	// Because the basket is just a DTO, this method must replicate every business rule instead of leveraging behavior on the aggregate; the routine becomes brittle and hard to mock.
	basket, err := s.basketRepo.Get(ctx, basketId)
	if err != nil {
		return err
	}

	discount, err := s.discountClient.GetDiscount(ctx, basket)
	if err != nil {
		return err
	}

	if basket.Status == models.StatusConfirmed {
		return BasketHasAlreadyBeenIssuedError
	}

	if len(basket.Items) == 0 {
		return ItemsSHouldNotBeEmptyError
	}

	if discount == nil {
		return errs.NewValueIsRequiredError("discount")
	}

	var sum = s.getTotal(basket)
	basket.Total = sum - sum*discount.Value
	basket.Status = models.StatusConfirmed

	err = s.basketRepo.Update(ctx, basket)
	if err != nil {
		return err
	}

	event := kafka.NewConfirmedDomainEvent(basket)
	err = s.basketConfirmedProducer.Publish(event)
	if err != nil {
		return err
	}

	return nil
}
