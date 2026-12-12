package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
)

type Payment struct {
	ID      string  `json:"id"`
	OrderID string  `json:"order_id"`
	Amount  float64 `json:"amount"`
	Status  string  `json:"status"`
}

var (
	payments = map[string]Payment{
		"pay_1": {ID: "pay_1", OrderID: "101", Amount: 1499, Status: "SUCCESS"},
	}
	mu sync.RWMutex
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"payment-service"}`))
	})

	mux.HandleFunc("GET /payments", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		list := make([]Payment, 0, len(payments))
		for _, p := range payments {
			list = append(list, p)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})

	mux.HandleFunc("POST /payments", func(w http.ResponseWriter, r *http.Request) {
		var p Payment
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		if p.ID == "" {
			p.ID = fmt.Sprintf("pay_%d", len(payments)+1)
		}
		if p.Status == "" {
			p.Status = "SUCCESS"
		}
		payments[p.ID] = p
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(p)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}
	log.Printf("payment-service running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
