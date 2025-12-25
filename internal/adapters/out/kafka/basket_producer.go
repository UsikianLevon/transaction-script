package kafka

import (
	"basket/internal/adapters/out/postgres/models"
	"basket/internal/pkg/ddd"
	"fmt"

	"github.com/google/uuid"
)

type BasketProducer interface {
	Publish(BasketConfirmed ddd.DomainEvent) error
}

var _ BasketProducer = &basketProducer{}

type basketProducer struct{}

func NewBasketProducer() (BasketProducer, error) {
	return &basketProducer{}, nil
}

func (p *basketProducer) Publish(event ddd.DomainEvent) error {
	fmt.Println(event.GetName())
	return nil
}

func NewConfirmedDomainEvent(basket *models.Basket) ddd.DomainEvent {
	var id uuid.UUID
	if basket != nil {
		id = basket.ID
	}

	return &basketConfirmedEvent{
		id:   id,
		name: "BasketConfirmed",
	}
}

type basketConfirmedEvent struct {
	id   uuid.UUID
	name string
}

func (e *basketConfirmedEvent) GetID() uuid.UUID {
	return e.id
}

func (e *basketConfirmedEvent) GetName() string {
	return e.name
}
