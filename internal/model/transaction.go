// Package model holds the domain types shared across the pipeline.
package model

// Transaction is one line item extracted from a money-report PDF.
type Transaction struct {
	// Date is normalized to ISO 8601 ("2006-01-02") by the extractor.
	Date string `json:"date"`
	// Category is model-inferred and best-effort (e.g. "Food", "Transport").
	Category string `json:"category"`
	// Description is the raw memo/merchant text.
	Description string `json:"description"`
	// Amount is signed: negative = expense, positive = income.
	Amount float64 `json:"amount"`
}
