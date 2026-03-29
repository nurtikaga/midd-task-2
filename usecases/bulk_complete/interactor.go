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

// Execute completes all orders concurrently.
// All errors are collected (not just the last one) and returned together.
// Writing to lastErr from multiple goroutines without synchronisation is a
// data race; we use a mutex-protected slice instead.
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

	// Return a combined error so the caller sees ALL failures, not just one.
	combined := errs[0]
	for _, e := range errs[1:] {
		combined = fmt.Errorf("%w; %w", combined, e)
	}
	return combined
}
