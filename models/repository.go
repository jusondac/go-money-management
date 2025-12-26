package models

import "sync"

// InMemoryRepository implements TransactionRepository
// Following Single Responsibility Principle - only handles data storage
type InMemoryRepository struct {
	transactions []Transaction
	nextID       int
	mu           sync.RWMutex
}

// NewInMemoryRepository creates a new in-memory repository
func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		transactions: make([]Transaction, 0),
		nextID:       1,
	}
}

// Add adds a new transaction to the repository
func (r *InMemoryRepository) Add(transaction Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	transaction.ID = r.nextID
	r.nextID++
	r.transactions = append(r.transactions, transaction)
	return nil
}

// GetAll returns all transactions
func (r *InMemoryRepository) GetAll() []Transaction {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Transaction, len(r.transactions))
	copy(result, r.transactions)
	return result
}

// GetByType returns transactions filtered by type
func (r *InMemoryRepository) GetByType(transactionType TransactionType) []Transaction {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Transaction, 0)
	for _, t := range r.transactions {
		if t.Type == transactionType {
			result = append(result, t)
		}
	}
	return result
}
