package main

import (
	"log"
	"net/http"
	"os"

	"example.com/canopy-call/internal/api"
	"example.com/canopy-call/internal/config"
	"example.com/canopy-call/internal/storage"
	"example.com/canopy-call/internal/telemetry"
	"example.com/canopy-call/internal/workflow"
)

func main() {
	cfg := config.Load(os.Getenv)
	metrics := telemetry.NewMetrics()
	store := storage.NewMemoryStore()
	service := workflow.NewService(store, metrics)
	handler := api.NewHandler(service, metrics)
	server := &http.Server{Addr: cfg.Address, Handler: handler.Routes(), ReadHeaderTimeout: cfg.ReadHeaderTimeout}
	log.Printf("canopy-call listening on %s", cfg.Address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
