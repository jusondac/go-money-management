package handlers

import (
	"time"

	"ff/models"
	"ff/panels"
)

// TransactionHandler handles transaction operations
// Following Single Responsibility Principle - only handles transaction business logic
type TransactionHandler struct {
	repository models.TransactionRepository
	listPanel  *panels.ListPanel
}

// NewTransactionHandler creates a new transaction handler
// Following Dependency Inversion Principle - depends on interfaces not concrete types
func NewTransactionHandler(repository models.TransactionRepository, listPanel *panels.ListPanel) *TransactionHandler {
	return &TransactionHandler{
		repository: repository,
		listPanel:  listPanel,
	}
}

// AddTransaction adds a new transaction
func (h *TransactionHandler) AddTransaction(date time.Time, price float64, description string, isIncome bool) error {
	transactionType := models.Outcome
	if isIncome {
		transactionType = models.Income
	}

	transaction := models.Transaction{
		Date:        date,
		Price:       price,
		Description: description,
		Type:        transactionType,
	}

	err := h.repository.Add(transaction)
	if err != nil {
		return err
	}

	// Refresh the list
	h.RefreshList()
	return nil
}

// RefreshList refreshes the transaction list display
func (h *TransactionHandler) RefreshList() {
	transactions := h.repository.GetAll()
	displayTransactions := make([]panels.TransactionDisplay, len(transactions))

	for i, t := range transactions {
		displayTransactions[i] = panels.TransactionDisplay{
			ID:          t.ID,
			Date:        t.Date.Format("2006-01-02"),
			Type:        string(t.Type),
			Price:       t.Price,
			Description: t.Description,
		}
	}

	h.listPanel.UpdateTransactions(displayTransactions)
}

// GetTotalIncome returns the total income
func (h *TransactionHandler) GetTotalIncome() float64 {
	transactions := h.repository.GetByType(models.Income)
	total := 0.0
	for _, t := range transactions {
		total += t.Price
	}
	return total
}

// GetTotalOutcome returns the total outcome
func (h *TransactionHandler) GetTotalOutcome() float64 {
	transactions := h.repository.GetByType(models.Outcome)
	total := 0.0
	for _, t := range transactions {
		total += t.Price
	}
	return total
}

// GetBalance returns the current balance
func (h *TransactionHandler) GetBalance() float64 {
	return h.GetTotalIncome() - h.GetTotalOutcome()
}
