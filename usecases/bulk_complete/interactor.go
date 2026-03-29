package bulk_complete

import (
	"context"
	"fmt"
	"sync"

	"github.com/nurtikaga/midd-task-2/contracts"
)

type Interactor struct {
	repo contracts.OrderRepository
}

func New(repo contracts.OrderRepository) *Interactor {
	return &Interactor{repo: repo}
}

func (uc *Interactor) Execute(ctx context.Context, orderIDs []string) error {
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)

	for _, id := range orderIDs {
		wg.Add(1)
		go func(orderID string) {
			defer wg.Done()

			order, err := uc.repo.Retrieve(ctx, orderID)
			if err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("retrieve %q: %w", orderID, err))
				mu.Unlock()
				return
			}

			if err := order.Complete(); err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("complete %q: %w", orderID, err))
				mu.Unlock()
				return
			}

			if err := uc.repo.CompleteInTx(ctx, order); err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("persist %q: %w", orderID, err))
				mu.Unlock()
			}
		}(id)
	}

	wg.Wait()

	if len(errs) == 0 {
		return nil
	}

	combined := errs[0]
	for _, e := range errs[1:] {
		combined = fmt.Errorf("%w; %w", combined, e)
	}
	return combined
}
