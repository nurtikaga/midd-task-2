# Answers

## Q1: Specific bug in `bulk_complete` — beyond "lost errors"

The assignment `lastErr = err` inside goroutines is a **data race**.

In Go, assignments to interface or pointer values are not guaranteed to be atomic. The Go memory model says: *"A read r of a variable v is allowed to observe a write w to v only if w happens before r and there is no other write to v that happens after w but before r."* Multiple concurrent writes with no happens-before relationship violate this.

**Concrete consequences beyond lost errors:**

1. **Torn read of the error interface.** In Go, an `error` is an interface — internally two words: a type pointer and a value pointer. A concurrent write can update one word while the reader reads the other, producing an error value whose type pointer points to one type and whose data pointer points to a different type. Dereferencing it causes a **panic or silent memory corruption**.

2. **The race detector crashes the program.** Running with `-race` (standard in CI) will report the race and abort, preventing deployment. In production builds the race is undefined behaviour.

3. **Non-deterministic result.** Even if no corruption happens in practice on x86 (which has strong memory ordering), the Go specification gives no guarantee. The result depends on goroutine scheduling — impossible to reproduce reliably.

4. **All but one error is silently discarded.** If 10 out of 100 orders fail, the caller sees one error and assumes nine others succeeded. Retrying only that one leaves nine orders in a broken state permanently.

**Fix:** Use a `sync.Mutex` to protect a `[]error` slice. Return a combined error wrapping all failures.

---

## Q2: `transfer_order` — state when `Update` succeeds but `CreateAuditLog` fails

### Database state
- `orders.customer_id` has already been set to `newCustomerID`. The transfer is committed.
- `audit_logs` has no row for this event. The transfer is invisible to any audit or compliance system.

The database is in a **partially consistent state**: the business fact (transfer) happened but the evidence (audit log) was never recorded.

### How to fix using the Plan pattern (two-phase approach)

The **Plan pattern** (also called "prepare then execute" or "effect list") works in two phases:

**Phase 1 — Plan (pure, no I/O):**  
The domain or usecase builds a description of what must happen — a struct or list of effects — without executing any of them.

```go
type TransferPlan struct {
    OrderID       string
    NewCustomerID string
    AuditEvent    string
}

func PlanTransfer(order *domain.Order, newCustomerID string) (*TransferPlan, error) {
    if err := order.Transfer(newCustomerID); err != nil {
        return nil, err
    }
    return &TransferPlan{
        OrderID:       order.ID,
        NewCustomerID: newCustomerID,
        AuditEvent:    "TRANSFERRED",
    }, nil
}
```

**Phase 2 — Execute (all I/O inside one transaction):**  
The repository receives the plan and executes every step atomically. Either the transaction commits (both update + audit log succeed) or it rolls back (neither persists).

```go
func (r *OrderRepo) ApplyTransferPlan(ctx context.Context, plan *TransferPlan) error {
    tx, _ := r.db.BeginTx(ctx, nil)
    defer tx.Rollback()
    // 1. update order
    tx.ExecContext(ctx, `UPDATE orders SET customer_id=$1 WHERE id=$2`, plan.NewCustomerID, plan.OrderID)
    // 2. insert audit log
    tx.ExecContext(ctx, `INSERT INTO audit_logs ...`, plan.OrderID, plan.AuditEvent, ...)
    return tx.Commit()
}
```

This guarantees atomicity: if the audit log insert fails, `tx.Commit()` never runs and `defer tx.Rollback()` undoes the update.

---

## Q3: Why `Complete(ctx context.Context, db *sql.DB)` violates architecture

The domain layer is the innermost ring of the application. It must depend on **nothing** — no framework, no database, no transport. `context.Context` and `*sql.DB` are infrastructure types.

**Violations:**
- `*sql.DB` couples the domain to a specific database driver. The domain cannot be tested without a real (or mocked) DB.
- `context.Context` is a request-scoped value from the HTTP/gRPC layer leaking into business rules. It also implies I/O, which domain entities must not perform.
- The domain entity performs a `db.ExecContext` call — a side effect. Pure functions must not write to external state.

**Correct signature:**

```go
// domain/order.go
func (o *Order) Complete() error {
    if o.Status != "CONFIRMED" {
        return ErrInvalidStatus
    }
    o.Status = "COMPLETED"
    return nil
}
```

The method only mutates `o` (pure transformation). The usecase receives the mutated entity and delegates persistence to the repository:

```go
// usecases/complete_order/interactor.go
order.Complete()             // domain rule — no I/O
repo.CompleteInTx(ctx, order) // infrastructure — DB write
```

---

## Q4: What else does ignoring the error from `Retrieve` hide?

```go
source, _ := uc.repo.Retrieve(ctx, req.FromAccountID)
```

Beyond "source could be nil" (which causes a nil-pointer panic on the next line):

1. **Context cancellation is swallowed.** If the caller cancelled the request (`ctx.Done()`), `Retrieve` returns `ctx.Err()` (e.g. `context.DeadlineExceeded`). Ignoring it means the operation continues after the client disconnected — wasting DB connections and goroutines.

2. **Temporary infrastructure errors are hidden.** A transient DB timeout or network blip returns an error. Ignoring it means the code proceeds with `source == nil` and either panics or silently operates on zero values, making the system appear to work when it actually failed.

3. **The account may not exist.** If `FromAccountID` does not exist in the DB, `Retrieve` returns `sql.ErrNoRows`. Ignoring this means the code attempts to transfer from a non-existent account. Depending on subsequent code, money could be created from nowhere or the operation silently does nothing.

4. **Observability is destroyed.** Errors trigger logs, metrics, and traces. Discarding the error means the failure is invisible to monitoring. Alerts do not fire. On-call engineers have no signal.

5. **The error could contain business-rule information.** For example, a domain error "account frozen" or "account not found" is indistinguishable from a DB error. Discarding both makes any error handling downstream impossible.
