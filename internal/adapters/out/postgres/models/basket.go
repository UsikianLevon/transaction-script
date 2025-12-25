package models

import "github.com/google/uuid"

type Basket struct {
	ID      uuid.UUID
	BuyerID uuid.UUID
	Items   []*Item
	Status  Status
	Total   float64
}
