package models

import "github.com/google/uuid"

type Good struct {
	ID          uuid.UUID
	Title       string
	Description string
	Price       float64
}

func (g *Good) GetId() uuid.UUID {
	return g.ID
}

func (g *Good) GetTitle() string {
	return g.Title
}

func (g *Good) GetDescription() string {
	return g.Description
}

func (g *Good) GetPrice() float64 {
	return g.Price
}

func (g *Good) GetQuantity() int {
	return 1
}
