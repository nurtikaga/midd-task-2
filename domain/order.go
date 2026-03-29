package domain

import (
	"errors"
	"time"
)

var ErrInvalidStatus = errors.New("order: invalid status transition")

type Order struct {
	ID         string
	CustomerID string
	Status     string
	TotalCents int64
	CreatedAt  time.Time
}

func (o *Order) Complete() error {
	if o.Status != "CONFIRMED" {
		return ErrInvalidStatus
	}
	o.Status = "COMPLETED"
	return nil
}

func (o *Order) Transfer(newCustomerID string) error {
	if newCustomerID == "" {
		return errors.New("order: newCustomerID must not be empty")
	}
	o.CustomerID = newCustomerID
	return nil
}
