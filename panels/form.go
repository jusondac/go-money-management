package panels

import (
	"fmt"
	"time"

	"github.com/rivo/tview"
)

// FormPanel represents the form input panel (Z in layout)
// Following Single Responsibility Principle - only handles form input
type FormPanel struct {
	*tview.Form
	dateField        *tview.InputField
	priceField       *tview.InputField
	descriptionField *tview.InputField
	incomeCheckbox   *tview.Checkbox
	outcomeCheckbox  *tview.Checkbox
	onSubmit         func(date time.Time, price float64, description string, isIncome bool)
}

// NewFormPanel creates a new form panel
func NewFormPanel(onSubmit func(date time.Time, price float64, description string, isIncome bool)) *FormPanel {
	form := tview.NewForm()
	form.SetBorder(true).SetTitle(" Transaction Form ").SetTitleAlign(tview.AlignLeft)

	panel := &FormPanel{
		Form:     form,
		onSubmit: onSubmit,
	}

	// Date input
	panel.dateField = tview.NewInputField().
		SetLabel("Date (YYYY-MM-DD)").
		SetFieldWidth(0).
		SetText(time.Now().Format("2006-01-02"))

	// Price input
	panel.priceField = tview.NewInputField().
		SetLabel("Price").
		SetFieldWidth(0)

	// Description input
	panel.descriptionField = tview.NewInputField().
		SetLabel("Description").
		SetFieldWidth(0)

	// Income checkbox
	panel.incomeCheckbox = tview.NewCheckbox().
		SetLabel("Income").
		SetChecked(true)

	// Outcome checkbox
	panel.outcomeCheckbox = tview.NewCheckbox().
		SetLabel("Outcome").
		SetChecked(false)

	// Add form items
	form.AddFormItem(panel.dateField)
	form.AddFormItem(panel.priceField)
	form.AddFormItem(panel.descriptionField)
	form.AddFormItem(panel.incomeCheckbox)
	form.AddFormItem(panel.outcomeCheckbox)

	// Add submit button
	form.AddButton("Submit", panel.handleSubmit)
	form.AddButton("Clear", panel.handleClear)

	// Link checkboxes (only one can be selected)
	panel.incomeCheckbox.SetChangedFunc(func(checked bool) {
		if checked {
			panel.outcomeCheckbox.SetChecked(false)
		}
	})

	panel.outcomeCheckbox.SetChangedFunc(func(checked bool) {
		if checked {
			panel.incomeCheckbox.SetChecked(false)
		}
	})

	return panel
}

// handleSubmit processes form submission
func (p *FormPanel) handleSubmit() {
	if p.onSubmit == nil {
		return
	}

	// Parse date
	dateStr := p.dateField.GetText()
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		date = time.Now()
	}

	// Parse price
	var price float64
	priceStr := p.priceField.GetText()
	_, _ = fmt.Sscanf(priceStr, "%f", &price)

	// Get description
	description := p.descriptionField.GetText()

	// Determine transaction type
	isIncome := p.incomeCheckbox.IsChecked()

	// Call callback
	p.onSubmit(date, price, description, isIncome)

	// Clear form
	p.handleClear()
}

// handleClear clears the form
func (p *FormPanel) handleClear() {
	p.dateField.SetText(time.Now().Format("2006-01-02"))
	p.priceField.SetText("")
	p.descriptionField.SetText("")
	p.incomeCheckbox.SetChecked(true)
	p.outcomeCheckbox.SetChecked(false)
}
