package main

import (
	"fmt"
	"time"

	"ff/handlers"
	"ff/models"
	"ff/panels"
	"ff/utils"

	"github.com/rivo/tview"
)

func main() {
	// Create application
	app := tview.NewApplication()

	// Initialize repository (Dependency Injection)
	repository := models.NewInMemoryRepository()

	// Create panels
	bannerPanel := panels.NewBannerPanel()
	listPanel := panels.NewListPanel()

	// Create handler (Dependency Injection following SOLID principles)
	transactionHandler := handlers.NewTransactionHandler(repository, listPanel)

	// Create form panel with callback
	formPanel := panels.NewFormPanel(func(date time.Time, price float64, description string, isIncome bool) {
		err := transactionHandler.AddTransaction(date, price, description, isIncome)
		if err != nil {
			// In a real application, you would show an error message to the user
			fmt.Printf("Error adding transaction: %v\n", err)
		}
	})

	// Create layout manager
	layoutManager := utils.NewLayoutManager(app)

	// Create layout grid with the specified pattern:
	// YYXX
	// YYXX
	// ZZXX
	// ZZXX
	grid := layoutManager.CreateLayout(bannerPanel, formPanel, listPanel)

	// Set root and focus
	layoutManager.SetRoot(grid).SetFocus(formPanel)

	// Initialize with empty list
	transactionHandler.RefreshList()

	// Run application
	if err := app.Run(); err != nil {
		panic(err)
	}
}
