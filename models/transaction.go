package models

import "time"

// TransactionType represents the type of transaction
type TransactionType string

const (
	Income  TransactionType = "Income"
	Outcome TransactionType = "Outcome"
)

// Transaction represents a financial transaction
type Transaction struct {
	ID          int
	Date        time.Time
	Price       float64
	Description string
	Type        TransactionType
}

// TransactionRepository defines the interface for transaction storage
// Following Interface Segregation Principle
type TransactionRepository interface {
	Add(transaction Transaction) error
	GetAll() []Transaction
	GetByType(transactionType TransactionType) []Transaction
}
