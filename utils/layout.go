package utils

import "github.com/rivo/tview"

// LayoutManager manages the application layout
// Following Single Responsibility Principle - only handles layout management
type LayoutManager struct {
	app *tview.Application
}

// NewLayoutManager creates a new layout manager
func NewLayoutManager(app *tview.Application) *LayoutManager {
	return &LayoutManager{
		app: app,
	}
}

// CreateLayout creates the layout grid with the specified pattern
// YYXX
// YYXX
// ZZXX
// ZZXX
func (lm *LayoutManager) CreateLayout(banner, form, list tview.Primitive) *tview.Grid {
	grid := tview.NewGrid().
		SetRows(0, 0, 0, 0). // 4 equal rows
		SetColumns(0, 0).    // 2 equal columns
		SetBorders(false)

	// Y = banner (top-left, 2 rows)
	grid.AddItem(banner, 0, 0, 2, 1, 0, 0, false)

	// X = list (right side, 4 rows)
	grid.AddItem(list, 0, 1, 4, 1, 0, 0, false)

	// Z = form (bottom-left, 2 rows)
	grid.AddItem(form, 2, 0, 2, 1, 0, 0, true)

	return grid
}

// SetRoot sets the root primitive for the application
func (lm *LayoutManager) SetRoot(root tview.Primitive) *LayoutManager {
	lm.app.SetRoot(root, true)
	return lm
}

// SetFocus sets focus to a specific primitive
func (lm *LayoutManager) SetFocus(primitive tview.Primitive) *LayoutManager {
	lm.app.SetFocus(primitive)
	return lm
}
