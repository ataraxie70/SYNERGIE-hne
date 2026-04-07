package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	// Root handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"service":"identity-service","version":"0.0.1","status":"healthy"}`)
	})

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy","timestamp":"%s"}`, getCurrentTimestamp())
	})

	// Metrics endpoint (placeholder)
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, "# HELP identity_requests_total Total number of requests\n")
		fmt.Fprintf(w, "# TYPE identity_requests_total counter\n")
		fmt.Fprintf(w, "identity_requests_total 0\n")
	})

	log.Printf("🚀 Identity Service starting on port %s\n", port)
	log.Printf("📊 Metrics available at http://localhost:%s/metrics\n", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func getCurrentTimestamp() string {
	// Placeholder - use time package in real implementation
	return "2026-04-07T12:00:00Z"
}
