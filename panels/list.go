package panels

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ListPanel represents the transaction list panel (X in layout)
// Following Single Responsibility Principle - only handles list display
type ListPanel struct {
	*tview.Table
}

// NewListPanel creates a new list panel
func NewListPanel() *ListPanel {
	table := tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false).
		SetFixed(1, 0)

	table.SetBorder(true).SetTitle(" Transactions ").SetTitleAlign(tview.AlignLeft)

	panel := &ListPanel{
		Table: table,
	}

	// Set headers
	panel.setHeaders()

	return panel
}

// setHeaders sets the table headers
func (p *ListPanel) setHeaders() {
	headers := []string{"ID", "Date", "Type", "Price", "Description"}
	expansions := []int{1, 1, 1, 1, 2}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorYellow).
			SetAlign(tview.AlignCenter).
			SetSelectable(false).
			SetAttributes(tcell.AttrBold).
			SetExpansion(expansions[i])
		p.SetCell(0, i, cell)
	}
}

// UpdateTransactions updates the list with new transactions
func (p *ListPanel) UpdateTransactions(transactions []TransactionDisplay) {
	// Clear existing rows (keep headers)
	rowCount := p.GetRowCount()
	for i := rowCount - 1; i > 0; i-- {
		p.RemoveRow(i)
	}

	// Add transaction rows
	for i, t := range transactions {
		row := i + 1

		// ID
		p.SetCell(row, 0, tview.NewTableCell(fmt.Sprintf("%d", t.ID)).
			SetAlign(tview.AlignCenter).
			SetTextColor(tcell.ColorWhite).
			SetExpansion(1)) // Date
		p.SetCell(row, 1, tview.NewTableCell(t.Date).
			SetAlign(tview.AlignCenter).
			SetTextColor(tcell.ColorWhite).
			SetExpansion(1)) // Type
		typeColor := tcell.ColorGreen
		if t.Type == "Outcome" {
			typeColor = tcell.ColorRed
		}
		p.SetCell(row, 2, tview.NewTableCell(t.Type).
			SetAlign(tview.AlignCenter).
			SetTextColor(typeColor).
			SetExpansion(1)) // Price
		priceText := fmt.Sprintf("$%.2f", t.Price)
		p.SetCell(row, 3, tview.NewTableCell(priceText).
			SetAlign(tview.AlignRight).
			SetTextColor(typeColor).
			SetExpansion(1))

		// Description
		p.SetCell(row, 4, tview.NewTableCell(t.Description).
			SetAlign(tview.AlignLeft).
			SetTextColor(tcell.ColorWhite).
			SetExpansion(2))
	}
}

// TransactionDisplay represents a transaction for display purposes
type TransactionDisplay struct {
	ID          int
	Date        string
	Type        string
	Price       float64
	Description string
}
