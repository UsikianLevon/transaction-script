package ddd

import "context"

type EventHandler interface {
	Handle(ctx context.Context, event DomainEvent) error
}

type Mediator interface {
	Subscribe(handler EventHandler, events ...DomainEvent)
	Publish(ctx context.Context, event DomainEvent) error
}

type mediator struct {
	handlers map[string][]EventHandler
}

func NewMediator() Mediator {
	return &mediator{handlers: make(map[string][]EventHandler)}
}

func (e *mediator) Subscribe(handler EventHandler, events ...DomainEvent) {
	for _, event := range events {
		handlers := e.handlers[event.GetName()]
		handlers = append(handlers, handler)
		e.handlers[event.GetName()] = handlers
	}
}

func (e *mediator) Publish(ctx context.Context, event DomainEvent) error {
	for _, handler := range e.handlers[event.GetName()] {
		err := handler.Handle(ctx, event)
		if err != nil {
			return err
		}
	}
	return nil
}
