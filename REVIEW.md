# Code Review

## Issue 1: Domain Layer Depends on Infrastructure
- **File:** `domain/order.go`
- **Line:** `func (o *Order) Complete(ctx context.Context, db *sql.DB) error`
- **Severity:** CRITICAL
- **Problem:** The domain entity imports `database/sql` and `context`. The domain layer must be pure — it must not know anything about persistence, transport, or any framework. This creates tight coupling and makes unit-testing the business rule impossible without a real database.
- **Impact:** The database implementation cannot be swapped. Tests require a live DB. The domain layer ceases to be a stable core.
- **Fix:** Remove both parameters. `Complete()` only mutates `o.Status` and returns an error. The caller (usecase) handles persistence.

---

## Issue 2: Missing Import for `errors`
- **File:** `domain/order.go`
- **Line:** `return errors.New("cannot complete")`
- **Severity:** CRITICAL (compile error)
- **Problem:** `errors` is used but not imported. The file imports `log` (which itself is an architecture violation) but not `errors`.
- **Impact:** The code does not compile.
- **Fix:** Import `errors`. Remove `log` (logging does not belong in the domain).

---

## Issue 3: Business Logic Logging in Domain
- **File:** `domain/order.go`
- **Line:** `log.Printf("Order %s completed", o.ID)`
- **Severity:** WARNING
- **Problem:** The domain layer calls `log`, which is a side effect and an infrastructure concern. The domain should be a pure function — same input, same output, no I/O.
- **Impact:** Log format is baked into the domain. Structured logging, tracing, or disabling logs requires modifying domain code.
- **Fix:** Remove the log call. The usecase or delivery layer can emit the log after a successful `Complete()`.

---

## Issue 4: `float64` Used for Money
- **File:** `domain/order.go`
- **Line:** `Total float64`
- **Severity:** CRITICAL
- **Problem:** IEEE 754 floating-point arithmetic cannot represent many decimal values exactly. For example, `0.1 + 0.2 != 0.3` in binary. Using `float64` for monetary amounts causes silent rounding errors that accumulate.
- **Impact:** Customers may be over- or undercharged. Financial reports will not reconcile. Regulatory violations in some jurisdictions.
- **Fix:** Use `int64` (store value in minor currency units, e.g. cents) or a fixed-precision decimal type.

---

## Issue 5: Data Race in `bulk_complete` — Writing to Shared Variable Without Lock
- **File:** `usecases/bulk_complete/interactor.go`
- **Lines:** `lastErr = err` (two occurrences inside goroutines)
- **Severity:** CRITICAL
- **Problem:** Multiple goroutines write to `lastErr` concurrently with no synchronisation. This is a data race as defined by the Go memory model.
- **What can go wrong in production:**
  1. **Torn write / read:** On some architectures an assignment is not atomic at the hardware level. A goroutine reading `lastErr` in `return lastErr` can observe a partially-written pointer — causing a crash or nonsense error value.
  2. **Lost errors:** Only the last writer wins. If five orders fail, the caller sees only one error. The other four silently disappear. Callers cannot retry or alert on them.
  3. **Non-determinism:** Which error "wins" changes between runs, making debugging impossible.
  4. **`go race` detector will flag this** and crash the binary in test/staging.
- **Fix:** Protect `errs` with a `sync.Mutex` and collect all errors into a slice. Return a combined error.

---

## Issue 6: Transaction Integrity Bug in `transfer_order`
- **File:** `usecases/transfer_order/interactor.go`
- **Lines:** `uc.repo.Update(...)` then `uc.repo.CreateAuditLog(...)`
- **Severity:** CRITICAL
- **Problem:** `Update` and `CreateAuditLog` are separate database calls with no enclosing transaction. If `Update` succeeds and `CreateAuditLog` fails (network blip, DB constraint, timeout), the order has a new `CustomerID` but there is no audit record.
- **Failure scenario:**
  1. `Update` succeeds → DB row now has `customer_id = newCustomerID`.
  2. `CreateAuditLog` fails → function returns an error.
  3. Caller retries → `Update` runs again (idempotent by coincidence) but the first transfer is already in the database with no audit trail.
  4. Compliance / fraud systems have no record of the transfer. Disputes cannot be resolved.
- **Fix:** Wrap both operations in a single DB transaction. If the audit log insert fails, roll back the customer update. Both succeed or neither does.

---

## Issue 7: Usecase Depends on Concrete Repo, Not Interface
- **File:** `usecases/complete_order/interactor.go`, `usecases/bulk_complete/interactor.go`, `usecases/transfer_order/interactor.go`
- **Severity:** WARNING
- **Problem:** All interactors embed `*repo.OrderRepo` (a concrete struct). Usecases should depend on an interface so they can be tested with mocks and so the persistence technology can be swapped.
- **Fix:** Introduce a `contracts.OrderRepository` interface. Interactors store that interface.

---

## Issue 8: Domain `Complete` Passes `*sql.DB` Received from `uc.repo.DB()`
- **File:** `usecases/complete_order/interactor.go`
- **Line:** `order.Complete(ctx, uc.repo.DB())`
- **Severity:** CRITICAL
- **Problem:** The usecase reaches into the repo to extract the raw `*sql.DB` and passes it to the domain entity. This punches a hole through every layer boundary: domain → usecase → repo → DB are all entangled.
- **Fix:** Eliminated by fixing Issue 1. The domain method takes no DB. The usecase calls `repo.CompleteInTx(ctx, order)`.

---

## Issue 9: Vague Error Message
- **File:** `domain/order.go`
- **Line:** `return errors.New("cannot complete")`
- **Severity:** WARNING
- **Problem:** The error does not say why. Callers cannot distinguish "wrong status" from other hypothetical domain errors. Logs are not actionable.
- **Fix:** Use a sentinel error (`ErrInvalidStatus`) or include the actual status: `fmt.Errorf("cannot complete order in status %q", o.Status)`.
