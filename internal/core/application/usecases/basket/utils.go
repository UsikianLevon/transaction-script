package application

import (
	"basket/internal/adapters/out/postgres/models"
	"basket/internal/pkg/errs"

	"github.com/google/uuid"
)

func (s *basketService) findItemByGoodId(basket *models.Basket, goodId uuid.UUID) (*models.Item, int, error) {
	if basket == nil {
		return nil, -1, errs.NewValueIsRequiredError("basket")
	}

	for index, item := range basket.Items {
		if item != nil && item.GoodID == goodId {
			return item, index, nil
		}
	}

	return nil, -1, nil
}

func (s *basketService) getTotal(basket *models.Basket) float64 {
	if basket == nil {
		return 0
	}

	var total float64
	for _, item := range basket.Items {
		if item != nil {
			total += item.Price
		}
	}

	return total
}
