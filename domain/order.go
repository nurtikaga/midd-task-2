package domain

import (
	"errors"
	"time"
)

// ErrInvalidStatus is returned when an order state transition is not allowed.
var ErrInvalidStatus = errors.New("order: invalid status transition")

// Order is a pure domain entity. It must NOT depend on any infrastructure
// (database, HTTP, logger). Business rules live here.
type Order struct {
	ID         string
	CustomerID string
	Status     string
	// Total is stored in cents (int64) to avoid float rounding errors.
	// Never use float64 for money.
	TotalCents int64
	CreatedAt  time.Time
}

// Complete transitions an order from CONFIRMED → COMPLETED.
// It returns a mutation descriptor rather than writing to the DB itself,
// keeping the domain layer pure and infrastructure-free.
func (o *Order) Complete() error {
	if o.Status != "CONFIRMED" {
		return ErrInvalidStatus
	}
	o.Status = "COMPLETED"
	return nil
}

// Transfer changes the customer who owns an order.
func (o *Order) Transfer(newCustomerID string) error {
	if newCustomerID == "" {
		return errors.New("order: newCustomerID must not be empty")
	}
	o.CustomerID = newCustomerID
	return nil
}
