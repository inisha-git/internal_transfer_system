package test

import (
	"bytes"
	"encoding/json"
	"errors"
	"internal_transfer_system/pkg/handler"
	"internal_transfer_system/pkg/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockService is a mock of the Service interface
type MockService struct {
	mock.Mock
}

func (m *MockService) CreateAccount(account *models.Account) error {
	args := m.Called(account)
	return args.Error(0)
}

func (m *MockService) GetAccount(accountID string) (*models.Account, error) {
	args := m.Called(accountID)
	return args.Get(0).(*models.Account), args.Error(1)
}

func (m *MockService) ProcessTransaction(sourceAccountID, destinationAccountID string, amount float64) error {
	args := m.Called(sourceAccountID, destinationAccountID, amount)
	return args.Error(0)
}

func TestCreateAccount(t *testing.T) {
	mockService := new(MockService)
	h := handler.NewHandler(mockService, logrus.New())

	account := &models.Account{AccountID: "123", Balance: 100.0}
	accountJSON, _ := json.Marshal(account)

	t.Run("Success", func(t *testing.T) {
		mockService.On("CreateAccount", account).Return(nil).Once()

		req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer(accountJSON))
		rr := httptest.NewRecorder()

		h.CreateAccount(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("Failure", func(t *testing.T) {
		mockService.On("CreateAccount", account).Return(errors.New("failed to create account")).Once()

		req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer(accountJSON))
		rr := httptest.NewRecorder()

		h.CreateAccount(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		mockService.AssertExpectations(t)
	})
}

func TestGetAccount(t *testing.T) {
	mockService := new(MockService)
	h := handler.NewHandler(mockService, logrus.New())

	account := &models.Account{AccountID: "123", Balance: 100.0}

	t.Run("Success", func(t *testing.T) {
		mockService.On("GetAccount", "123").Return(account, nil).Once()

		req, _ := http.NewRequest("GET", "/accounts/123", nil)
		rr := httptest.NewRecorder()

		// Need to use a router to parse the URL parameter
		router := mux.NewRouter()
		router.HandleFunc("/accounts/{account_id}", h.GetAccount)
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("Not Found", func(t *testing.T) {
		mockService.On("GetAccount", "456").Return((*models.Account)(nil), errors.New("account not found")).Once()

		req, _ := http.NewRequest("GET", "/accounts/456", nil)
		rr := httptest.NewRecorder()

		router := mux.NewRouter()
		router.HandleFunc("/accounts/{account_id}", h.GetAccount)
		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
		mockService.AssertExpectations(t)
	})
}

func TestCreateTransaction(t *testing.T) {
	mockService := new(MockService)
	h := handler.NewHandler(mockService, logrus.New())

	transaction := &models.Transaction{SourceAccountID: "123", DestinationAccountID: "456", Amount: 50.0}
	transactionJSON, _ := json.Marshal(transaction)

	t.Run("Success", func(t *testing.T) {
		mockService.On("ProcessTransaction", "123", "456", 50.0).Return(nil).Once()

		req, _ := http.NewRequest("POST", "/transactions", bytes.NewBuffer(transactionJSON))
		rr := httptest.NewRecorder()

		h.CreateTransaction(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("Failure", func(t *testing.T) {
		mockService.On("ProcessTransaction", "123", "456", 50.0).Return(errors.New("insufficient funds")).Once()

		req, _ := http.NewRequest("POST", "/transactions", bytes.NewBuffer(transactionJSON))
		rr := httptest.NewRecorder()

		h.CreateTransaction(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		mockService.AssertExpectations(t)
	})
}
