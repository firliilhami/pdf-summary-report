// Package extractor turns a money-report PDF into structured transactions using
// a pluggable AI provider.
package extractor

import (
	"context"
	"fmt"

	"github.com/firliilhami/pdf-money-report/internal/config"
	"github.com/firliilhami/pdf-money-report/internal/model"
)

// Extractor extracts transactions from the raw bytes of a PDF.
type Extractor interface {
	Extract(ctx context.Context, pdf []byte) ([]model.Transaction, error)
}

// New returns the Extractor configured by cfg.AIProvider. Adding a new provider
// means adding a case here and its implementation file - the pipeline is
// unaffected.
func New(ctx context.Context, cfg *config.Config) (Extractor, error) {
	switch cfg.AIProvider {
	case "gemini", "":
		return newGemini(ctx, cfg.GeminiAPIKey, cfg.GeminiModel)
	default:
		return nil, fmt.Errorf("unknown AI_PROVIDER %q", cfg.AIProvider)
	}
}

// extractPrompt is the shared instruction given to any provider. Keeping it here
// (not per-provider) means every backend extracts with identical rules.
const extractPrompt = `You are a precise financial-statement parser. The attached PDF is a bank or broker transaction statement.

Extract every transaction line item. For each one return:
- date: the transaction date, normalized to ISO 8601 "YYYY-MM-DD".
- category: a short spending/income category you infer (e.g. "Food", "Transport", "Salary", "Transfer", "Fees"). Best-effort.
- description: the merchant or memo text as printed.
- amount: a number. Use NEGATIVE for money leaving the account (expenses, debits, purchases) and POSITIVE for money coming in (income, credits, deposits). No currency symbols or thousands separators.

Rules:
- Only real transaction rows. Skip headers, subtotals, running balances, and summary lines.
- If a year is not printed on a row, infer it from the statement period.
- If you cannot find any transactions, return an empty list.`
