package main

import (
	"internal_transfer_system/pkg/db"
	"internal_transfer_system/pkg/handler"
	"internal_transfer_system/pkg/logger"
	"internal_transfer_system/pkg/repository"
	"internal_transfer_system/pkg/service"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize logger
	log := logger.NewLogger()
	log.Info("Starting Internal Transfer System API...")

	// Initialize database
	db, err := db.Init()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	log.Info("Database connection established")


	// Initialize repository, service, and handler
	repo := repository.NewGormRepository(db)
	service := service.NewAppService(repo)
	h := handler.NewHandler(service, log)

	// Create a new router
	router := mux.NewRouter()

	// API routes
	router.HandleFunc("/accounts", h.CreateAccount).Methods("POST")
	router.HandleFunc("/accounts/{account_id}", h.GetAccount).Methods("GET")
	router.HandleFunc("/transactions", h.CreateTransaction).Methods("POST")

	// A simple health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}).Methods("GET")

	// Start the server
	log.Info("Server starting on port 8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}


