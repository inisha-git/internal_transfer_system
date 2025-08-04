package handler

import (
	"encoding/json"
	"internal_transfer_system/pkg/models"
	"internal_transfer_system/pkg/service"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// Handler holds the service and logger.
type Handler struct {
	Service service.Service
	Log     *logrus.Logger
}

// NewHandler creates a new Handler.
func NewHandler(s service.Service, log *logrus.Logger) *Handler {
	return &Handler{Service: s, Log: log}
}

// CreateAccount handles the creation of a new account.
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var account models.Account
	if err := json.NewDecoder(r.Body).Decode(&account); err != nil {
		h.Log.Errorf("Failed to decode request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.Service.CreateAccount(&account); err != nil {
		h.Log.Errorf("Failed to create account: %v", err)
		http.Error(w, "Failed to create account", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GetAccount handles fetching an account's details.
func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]

	account, err := h.Service.GetAccount(accountID)
	if err != nil {
		h.Log.Errorf("Failed to get account: %v", err)
		http.Error(w, "Account not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(account)
}

// CreateTransaction handles processing a new transaction.
func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var transaction models.Transaction
	if err := json.NewDecoder(r.Body).Decode(&transaction); err != nil {
		h.Log.Errorf("Failed to decode request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := h.Service.ProcessTransaction(transaction.SourceAccountID, transaction.DestinationAccountID, transaction.Amount)
	if err != nil {
		h.Log.Errorf("Failed to process transaction: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
