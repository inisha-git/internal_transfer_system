package repository

import (
	"internal_transfer_system/pkg/models"

	"gorm.io/gorm"
)

// Repository defines the interface for database operations.
// We use an interface to allow for mocking in tests.
type Repository interface {
	CreateAccount(account *models.Account) error
	GetAccountByAccountID(accountID string) (*models.Account, error)
	CreateTransaction(tx *gorm.DB, transaction *models.Transaction) error
	UpdateAccount(tx *gorm.DB, account *models.Account) error
	RunInTransaction(fn func(tx *gorm.DB) error) error
}

// GormRepository is the GORM implementation of our repository.
type GormRepository struct {
	DB *gorm.DB
}

// NewGormRepository creates a new GormRepository.
func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{DB: db}
}

// CreateAccount creates a new account in the database.
func (r *GormRepository) CreateAccount(account *models.Account) error {
	return r.DB.Create(account).Error
}

// GetAccountByAccountID retrieves an account by its AccountID.
func (r *GormRepository) GetAccountByAccountID(accountID string) (*models.Account, error) {
	var account models.Account
	if err := r.DB.Where("account_id = ?", accountID).First(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// CreateTransaction creates a new transaction record within a database transaction.
func (r *GormRepository) CreateTransaction(tx *gorm.DB, transaction *models.Transaction) error {
	return tx.Create(transaction).Error
}

// UpdateAccount updates an existing account's details within a database transaction.
func (r *GormRepository) UpdateAccount(tx *gorm.DB, account *models.Account) error {
	return tx.Save(account).Error
}

// RunInTransaction executes the given function within a single database transaction.
func (r *GormRepository) RunInTransaction(fn func(tx *gorm.DB) error) error {
	return r.DB.Transaction(fn)
}
