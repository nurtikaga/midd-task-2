package contracts

import (
	"context"

	"github.com/nurtikaga/midd-task-2/domain"
)

// OrderRepository defines the persistence contract for orders.
// Usecases depend on this interface, never on a concrete repo.
type OrderRepository interface {
	Retrieve(ctx context.Context, orderID string) (*domain.Order, error)
	Update(ctx context.Context, order *domain.Order) error
	// CompleteInTx atomically sets status=COMPLETED for the given order.
	// Implemented by the repo using a DB transaction.
	CompleteInTx(ctx context.Context, order *domain.Order) error
	// TransferInTx atomically updates CustomerID and writes an audit log entry.
	// If either operation fails the whole transaction is rolled back.
	TransferInTx(ctx context.Context, order *domain.Order, newCustomerID string) error
}
