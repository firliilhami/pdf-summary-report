// Package pipeline orchestrates the end-to-end flow: download the PDF, extract
// transactions, append them to the sheet, and reply to the chat.
package pipeline

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/firliilhami/pdf-money-report/internal/extractor"
	"github.com/firliilhami/pdf-money-report/internal/model"
	"github.com/firliilhami/pdf-money-report/internal/sheets"
	"github.com/firliilhami/pdf-money-report/internal/telegram"
)

// Pipeline ties the collaborators together.
type Pipeline struct {
	tg        *telegram.Client
	extractor extractor.Extractor
	sheets    *sheets.Writer
	timeout   time.Duration
}

// New builds a Pipeline.
func New(tg *telegram.Client, ex extractor.Extractor, sh *sheets.Writer) *Pipeline {
	return &Pipeline{tg: tg, extractor: ex, sheets: sh, timeout: 90 * time.Second}
}

// HandlePDF is the telegram.PDFHandler. It reports progress and the final
// outcome back to the chat, and never panics out to the webhook.
func (p *Pipeline) HandlePDF(ctx context.Context, chatID int64, doc telegram.Document) {
	// Detach from the request context so processing survives to completion, but
	// keep a hard bound so a stuck model call can't hang the handler.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), p.timeout)
	defer cancel()

	_ = p.tg.SendMessage(ctx, chatID, fmt.Sprintf("Got %q, extracting transactions...", doc.FileName))

	if err := p.process(ctx, chatID, doc); err != nil {
		log.Printf("pipeline: %v", err)
		_ = p.tg.SendMessage(ctx, chatID, "Sorry, I couldn't process that PDF: "+err.Error())
	}
}

func (p *Pipeline) process(ctx context.Context, chatID int64, doc telegram.Document) error {
	filePath, err := p.tg.GetFile(ctx, doc.FileID)
	if err != nil {
		return fmt.Errorf("get file: %w", err)
	}
	pdf, err := p.tg.DownloadFile(ctx, filePath)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}

	txns, counts, err := p.ProcessPDF(ctx, pdf, true)
	if err != nil {
		return err
	}
	if len(txns) == 0 {
		return p.tg.SendMessage(ctx, chatID, "I didn't find any transactions in that PDF.")
	}

	return p.tg.SendMessage(ctx, chatID, summarize(txns, counts))
}

// ProcessPDF is the transport-agnostic core: extract transactions and, when
// writeSheet is true and a sheet is configured, append them. It's shared by the
// Telegram path and the dev upload endpoint. counts is nil when nothing was
// written to the sheet.
func (p *Pipeline) ProcessPDF(ctx context.Context, pdf []byte, writeSheet bool) ([]model.Transaction, map[string]int, error) {
	txns, err := p.extractor.Extract(ctx, pdf)
	if err != nil {
		return nil, nil, fmt.Errorf("extract: %w", err)
	}
	if len(txns) == 0 || !writeSheet || p.sheets == nil {
		return txns, nil, nil
	}
	counts, err := p.sheets.Append(ctx, txns)
	if err != nil {
		return txns, nil, fmt.Errorf("append to sheet: %w", err)
	}
	return txns, counts, nil
}

// summarize builds the confirmation reply: total count, net amount, and a
// per-month breakdown.
func summarize(txns []model.Transaction, counts map[string]int) string {
	var net float64
	for _, t := range txns {
		net += t.Amount
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Added %d transaction(s). Net: %.2f\n", len(txns), net)

	months := make([]string, 0, len(counts))
	for m := range counts {
		months = append(months, m)
	}
	sort.Strings(months)
	for _, m := range months {
		fmt.Fprintf(&b, "  %s: %d row(s)\n", m, counts[m])
	}
	return strings.TrimRight(b.String(), "\n")
}
