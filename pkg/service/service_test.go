package service

import (
	"errors"
	"internal_transfer_system/pkg/models"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockRepository is a mock implementation of the Repository interface.
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) CreateAccount(account *models.Account) error {
	args := m.Called(account)
	return args.Error(0)
}

func (m *MockRepository) GetAccountByAccountID(accountID string) (*models.Account, error) {
	args := m.Called(accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Account), args.Error(1)
}

func (m *MockRepository) CreateTransaction(tx *gorm.DB, transaction *models.Transaction) error {
	args := m.Called(tx, transaction)
	return args.Error(0)
}

func (m *MockRepository) UpdateAccount(tx *gorm.DB, account *models.Account) error {
	args := m.Called(tx, account)
	return args.Error(0)
}

func (m *MockRepository) RunInTransaction(fn func(tx *gorm.DB) error) error {
	// This mock implementation just runs the function directly.
	// In a real test, you might want to pass a mock tx object.
	return fn(nil) // Passing nil as we don't use the tx object in the mock methods
}

func TestProcessTransaction_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	service := NewAppService(mockRepo)

	sourceAccount := &models.Account{AccountID: "123", Balance: 1000}
	destinationAccount := &models.Account{AccountID: "456", Balance: 500}

	// Mock expectations
	mockRepo.On("GetAccountByAccountID", "123").Return(sourceAccount, nil)
	mockRepo.On("GetAccountByAccountID", "456").Return(destinationAccount, nil)
	mockRepo.On("UpdateAccount", mock.Anything, mock.Anything).Return(nil).Twice()
	mockRepo.On("CreateTransaction", mock.Anything, mock.Anything).Return(nil)

	err := service.ProcessTransaction("123", "456", 100)

	assert.NoError(t, err)
	assert.Equal(t, 900.0, sourceAccount.Balance)
	assert.Equal(t, 600.0, destinationAccount.Balance)
	mockRepo.AssertExpectations(t)
}

func TestProcessTransaction_InsufficientFunds(t *testing.T) {
	mockRepo := new(MockRepository)
	service := NewAppService(mockRepo)

	sourceAccount := &models.Account{AccountID: "123", Balance: 50}
	destinationAccount := &models.Account{AccountID: "456", Balance: 500}

	// Mock expectations
	mockRepo.On("GetAccountByAccountID", "123").Return(sourceAccount, nil)
	mockRepo.On("GetAccountByAccountID", "456").Return(destinationAccount, nil)

	err := service.ProcessTransaction("123", "456", 100)

	assert.Error(t, err)
	assert.Equal(t, "insufficient funds", err.Error())
	mockRepo.AssertExpectations(t)
}

func TestProcessTransaction_SourceAccountNotFound(t *testing.T) {
	mockRepo := new(MockRepository)
	service := NewAppService(mockRepo)

	// Mock expectations
	mockRepo.On("GetAccountByAccountID", "123").Return(nil, errors.New("not found"))

	err := service.ProcessTransaction("123", "456", 100)

	assert.Error(t, err)
	assert.Equal(t, "source account not found", err.Error())
	mockRepo.AssertExpectations(t)
}
