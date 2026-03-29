package complete_order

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

func (uc *Interactor) Execute(ctx context.Context, orderID string) error {
	order, err := uc.repo.Retrieve(ctx, orderID)
	if err != nil {
		return fmt.Errorf("complete_order: retrieve: %w", err)
	}

	// Domain rule is applied on the pure domain entity.
	if err := order.Complete(); err != nil {
		return fmt.Errorf("complete_order: %w", err)
	}

	// Persistence is delegated to the repo, which wraps it in a transaction.
	if err := uc.repo.CompleteInTx(ctx, order); err != nil {
		return fmt.Errorf("complete_order: persist: %w", err)
	}

	return nil
}
