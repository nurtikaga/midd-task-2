package transfer_order

import (
	"context"
	"fmt"

	"github.com/nurtikaga/midd-task-2/contracts"
)

type Interactor struct {
	repo contracts.OrderRepository
}

func New(repo contracts.OrderRepository) *Interactor {
	return &Interactor{repo: repo}
}

// Execute transfers an order to a new customer atomically.
// In the original code, Update and CreateAuditLog were two separate DB calls
// with no transaction; if CreateAuditLog failed the order was already updated —
// leaving the database in an inconsistent state.
// Now both operations happen inside a single transaction in TransferInTx.
func (uc *Interactor) Execute(ctx context.Context, orderID, newCustomerID string) error {
	order, err := uc.repo.Retrieve(ctx, orderID)
	if err != nil {
		return fmt.Errorf("transfer_order: retrieve: %w", err)
	}

	// Apply domain rule (validates newCustomerID is non-empty, etc.)
	if err := order.Transfer(newCustomerID); err != nil {
		return fmt.Errorf("transfer_order: domain: %w", err)
	}

	// Both the update and the audit log are committed atomically.
	if err := uc.repo.TransferInTx(ctx, order, newCustomerID); err != nil {
		return fmt.Errorf("transfer_order: persist: %w", err)
	}

	return nil
}
