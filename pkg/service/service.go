package service

import (
	"errors"
	"internal_transfer_system/pkg/models"
	"internal_transfer_system/pkg/repository"

	"gorm.io/gorm"
)

// Service defines the interface for our application's business logic.
type Service interface {
	CreateAccount(account *models.Account) error
	GetAccount(accountID string) (*models.Account, error)
	ProcessTransaction(sourceAccountID, destinationAccountID string, amount float64) error
}

// AppService is the implementation of our Service interface.
type AppService struct {
	Repo repository.Repository
}

// NewAppService creates a new AppService.
func NewAppService(repo repository.Repository) *AppService {
	return &AppService{Repo: repo}
}

// CreateAccount creates a new account.
func (s *AppService) CreateAccount(account *models.Account) error {
	return s.Repo.CreateAccount(account)
}

// GetAccount retrieves an account by its ID.
func (s *AppService) GetAccount(accountID string) (*models.Account, error) {
	return s.Repo.GetAccountByAccountID(accountID)
}

// ProcessTransaction handles the logic for transferring funds between accounts.
func (s *AppService) ProcessTransaction(sourceAccountID, destinationAccountID string, amount float64) error {
	// The entire process is wrapped in a transaction to ensure atomicity.
	return s.Repo.RunInTransaction(func(tx *gorm.DB) error {
		// 1. Get source and destination accounts within the transaction.
		sourceAccount, err := s.Repo.GetAccountByAccountID(sourceAccountID)
		if err != nil {
			return errors.New("source account not found")
		}

		destinationAccount, err := s.Repo.GetAccountByAccountID(destinationAccountID)
		if err != nil {
			return errors.New("destination account not found")
		}

		// 2. Check for sufficient balance.
		if sourceAccount.Balance < amount {
			return errors.New("insufficient funds")
		}

		// 3. Update balances.
		sourceAccount.Balance -= amount
		destinationAccount.Balance += amount

		if err := s.Repo.UpdateAccount(tx, sourceAccount); err != nil {
			return err
		}
		if err := s.Repo.UpdateAccount(tx, destinationAccount); err != nil {
			return err
		}

		// 4. Create the transaction record.
		transaction := &models.Transaction{
			SourceAccountID:      sourceAccountID,
			DestinationAccountID: destinationAccountID,
			Amount:               amount,
		}

		return s.Repo.CreateTransaction(tx, transaction)
	})
}
