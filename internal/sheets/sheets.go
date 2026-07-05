// Package sheets appends extracted transactions to a Google Sheet, one tab per
// month, creating tabs on demand.
package sheets

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/firliilhami/pdf-money-report/internal/config"
	"github.com/firliilhami/pdf-money-report/internal/model"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

var header = []any{"Date", "Category", "Description", "Amount"}

// Writer appends transactions to a spreadsheet.
type Writer struct {
	srv           *sheets.Service
	spreadsheetID string
}

// New builds a Writer. When cfg.GoogleCredentialsFile is set it authenticates
// with that service-account key; otherwise it uses Application Default
// Credentials (e.g. Cloud Run's built-in service account).
func New(ctx context.Context, cfg *config.Config) (*Writer, error) {
	opts := []option.ClientOption{option.WithScopes(sheets.SpreadsheetsScope)}
	if cfg.GoogleCredentialsFile != "" {
		opts = append(opts, option.WithCredentialsFile(cfg.GoogleCredentialsFile))
	}
	srv, err := sheets.NewService(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("sheets: new service: %w", err)
	}
	return &Writer{srv: srv, spreadsheetID: cfg.GoogleSheetID}, nil
}

// Append writes the transactions to their monthly tabs, creating any tab that
// does not yet exist. It returns the per-tab counts that were written.
func (w *Writer) Append(ctx context.Context, txns []model.Transaction) (map[string]int, error) {
	byMonth := groupByMonth(txns)

	existing, err := w.existingTabs(ctx)
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int, len(byMonth))
	for _, tab := range sortedKeys(byMonth) {
		rows := byMonth[tab]
		if !existing[tab] {
			if err := w.createTab(ctx, tab); err != nil {
				return nil, err
			}
			existing[tab] = true
		}
		if err := w.appendRows(ctx, tab, rows); err != nil {
			return nil, err
		}
		counts[tab] = len(rows)
	}
	return counts, nil
}

func (w *Writer) existingTabs(ctx context.Context) (map[string]bool, error) {
	ss, err := w.srv.Spreadsheets.Get(w.spreadsheetID).Context(ctx).Fields("sheets.properties.title").Do()
	if err != nil {
		return nil, fmt.Errorf("sheets: get spreadsheet: %w", err)
	}
	tabs := make(map[string]bool, len(ss.Sheets))
	for _, s := range ss.Sheets {
		if s.Properties != nil {
			tabs[s.Properties.Title] = true
		}
	}
	return tabs, nil
}

func (w *Writer) createTab(ctx context.Context, title string) error {
	_, err := w.srv.Spreadsheets.BatchUpdate(w.spreadsheetID, &sheets.BatchUpdateSpreadsheetRequest{
		Requests: []*sheets.Request{{
			AddSheet: &sheets.AddSheetRequest{
				Properties: &sheets.SheetProperties{Title: title},
			},
		}},
	}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("sheets: create tab %q: %w", title, err)
	}
	// Seed the header row so a fresh tab is self-describing.
	return w.appendValues(ctx, title, [][]any{header})
}

func (w *Writer) appendRows(ctx context.Context, tab string, txns []model.Transaction) error {
	values := make([][]any, len(txns))
	for i, t := range txns {
		values[i] = []any{t.Date, t.Category, t.Description, t.Amount}
	}
	return w.appendValues(ctx, tab, values)
}

func (w *Writer) appendValues(ctx context.Context, tab string, values [][]any) error {
	rng := tab + "!A:D"
	_, err := w.srv.Spreadsheets.Values.Append(w.spreadsheetID, rng, &sheets.ValueRange{Values: values}).
		ValueInputOption("USER_ENTERED").
		InsertDataOption("INSERT_ROWS").
		Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("sheets: append to %q: %w", tab, err)
	}
	return nil
}

// monthTab derives the YYYY-MM tab name from a transaction date. Dates that
// don't parse land in an "unknown" tab so nothing is silently dropped.
func monthTab(date string) string {
	if t, err := time.Parse("2006-01-02", date); err == nil {
		return t.Format("2006-01")
	}
	if len(date) >= 7 {
		if _, err := time.Parse("2006-01", date[:7]); err == nil {
			return date[:7]
		}
	}
	return "unknown"
}

func groupByMonth(txns []model.Transaction) map[string][]model.Transaction {
	out := make(map[string][]model.Transaction)
	for _, t := range txns {
		tab := monthTab(t.Date)
		out[tab] = append(out[tab], t)
	}
	return out
}

func sortedKeys(m map[string][]model.Transaction) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
