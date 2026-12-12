package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
)

type Notification struct {
	ID      string `json:"id"`
	UserID  string `json:"user_id"`
	Message string `json:"message"`
}

var (
	notifications = map[string]Notification{
		"notif_1": {ID: "notif_1", UserID: "1", Message: "Welcome to Ecom Lab!"},
	}
	mu sync.RWMutex
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"notification-service"}`))
	})

	mux.HandleFunc("GET /notifications", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		list := make([]Notification, 0, len(notifications))
		for _, n := range notifications {
			list = append(list, n)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})

	mux.HandleFunc("POST /notifications", func(w http.ResponseWriter, r *http.Request) {
		var n Notification
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		if n.ID == "" {
			n.ID = fmt.Sprintf("notif_%d", len(notifications)+1)
		}
		notifications[n.ID] = n
		mu.Unlock()
		log.Printf("Notification sent to user %s: %s", n.UserID, n.Message)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(n)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}
	log.Printf("notification-service running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
