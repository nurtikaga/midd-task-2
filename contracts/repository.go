package contracts

import (
	"context"

	"github.com/nurtikaga/midd-task-2/domain"
)

type OrderRepository interface {
	Retrieve(ctx context.Context, orderID string) (*domain.Order, error)
	Update(ctx context.Context, order *domain.Order) error
	CompleteInTx(ctx context.Context, order *domain.Order) error
	TransferInTx(ctx context.Context, order *domain.Order, newCustomerID string) error
}
