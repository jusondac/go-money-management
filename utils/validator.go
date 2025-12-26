package utils

// Validator provides validation utilities
// Following Single Responsibility Principle - only handles validation
type Validator struct{}

// NewValidator creates a new validator
func NewValidator() *Validator {
	return &Validator{}
}

// IsValidPrice checks if a price value is valid
func (v *Validator) IsValidPrice(price float64) bool {
	return price >= 0
}

// IsValidDescription checks if a description is valid
func (v *Validator) IsValidDescription(description string) bool {
	return len(description) > 0 && len(description) <= 200
}
