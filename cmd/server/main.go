package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"

	"github.com/nurtikaga/midd-task-2/repo"
	"github.com/nurtikaga/midd-task-2/usecases/bulk_complete"
	"github.com/nurtikaga/midd-task-2/usecases/complete_order"
	"github.com/nurtikaga/midd-task-2/usecases/transfer_order"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://orders:orders@localhost:5432/orders?sslmode=disable"
	}

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer db.Close()

	orderRepo := repo.New(db)
	completeUC := complete_order.New(orderRepo)
	bulkUC := bulk_complete.New(orderRepo)
	transferUC := transfer_order.New(orderRepo)

	mux := http.NewServeMux()

	// POST /orders/{id}/complete
	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		// /orders/{id}/complete
		if len(parts) == 3 && parts[2] == "complete" && r.Method == http.MethodPost {
			orderID := parts[1]
			if err := completeUC.Execute(r.Context(), orderID); err != nil {
				jsonError(w, err.Error(), http.StatusUnprocessableEntity)
				return
			}
			jsonOK(w, map[string]string{"status": "completed", "order_id": orderID})
			return
		}
		// /orders/{id}/transfer
		if len(parts) == 3 && parts[2] == "transfer" && r.Method == http.MethodPost {
			orderID := parts[1]
			var body struct {
				NewCustomerID string `json:"new_customer_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				jsonError(w, "invalid json", http.StatusBadRequest)
				return
			}
			if err := transferUC.Execute(r.Context(), orderID, body.NewCustomerID); err != nil {
				jsonError(w, err.Error(), http.StatusUnprocessableEntity)
				return
			}
			jsonOK(w, map[string]string{"status": "transferred", "order_id": orderID})
			return
		}
		http.NotFound(w, r)
	})

	// POST /orders/bulk-complete
	mux.HandleFunc("/orders/bulk-complete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			OrderIDs []string `json:"order_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			jsonError(w, "invalid json", http.StatusBadRequest)
			return
		}
		if err := bulkUC.Execute(r.Context(), body.OrderIDs); err != nil {
			jsonError(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		jsonOK(w, map[string]any{"status": "ok", "completed": len(body.OrderIDs)})
	})

	// GET /healthz
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			jsonError(w, "db unavailable", http.StatusServiceUnavailable)
			return
		}
		jsonOK(w, map[string]string{"status": "ok"})
	})

	addr := ":8080"
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// openDB retries the connection for up to 15 seconds (useful when the DB
// container starts slower than the app container).
func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if err = db.Ping(); err == nil {
			return db, nil
		}
		log.Printf("waiting for db: %v", err)
		time.Sleep(time.Second)
	}
	return nil, err
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
