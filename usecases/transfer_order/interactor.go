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

func (uc *Interactor) Execute(ctx context.Context, orderID, newCustomerID string) error {
	order, err := uc.repo.Retrieve(ctx, orderID)
	if err != nil {
		return fmt.Errorf("transfer_order: retrieve: %w", err)
	}

	if err := order.Transfer(newCustomerID); err != nil {
		return fmt.Errorf("transfer_order: domain: %w", err)
	}

	if err := uc.repo.TransferInTx(ctx, order, newCustomerID); err != nil {
		return fmt.Errorf("transfer_order: persist: %w", err)
	}

	return nil
}
