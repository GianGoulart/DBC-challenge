package entities

import (
	"time"

	"kafka-consumer-microservice/internal/domain/valueobjects"
)

type Order struct {
	ID        valueobjects.OrderID
	Status    valueobjects.Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewOrder(id valueobjects.OrderID, status valueobjects.Status) *Order {
	now := time.Now()
	return &Order{
		ID:        id,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (o *Order) UpdateStatus(newStatus valueobjects.Status) {
	o.Status = newStatus
	o.UpdatedAt = time.Now()
}

func (o *Order) IsFaturado() bool {
	return o.Status.IsFaturado()
}

func (o *Order) GetID() valueobjects.OrderID {
	return o.ID
}

func (o *Order) GetStatus() valueobjects.Status {
	return o.Status
}
