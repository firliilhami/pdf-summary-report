// Command server runs the PDF-money-report Telegram bot. It receives PDFs
// either by long-polling (TRANSPORT=polling, suits a VPS) or via a webhook
// (TRANSPORT=webhook, suits Cloud Run), extracts transactions, and appends them
// to a Google Sheet.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/firliilhami/pdf-money-report/internal/config"
	"github.com/firliilhami/pdf-money-report/internal/extractor"
	"github.com/firliilhami/pdf-money-report/internal/pipeline"
	"github.com/firliilhami/pdf-money-report/internal/sheets"
	"github.com/firliilhami/pdf-money-report/internal/telegram"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Cancelled on SIGINT/SIGTERM; drives both the poller and HTTP shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ex, err := extractor.New(ctx, cfg)
	if err != nil {
		return err
	}

	// Sheets is optional in dev mode so you can test extraction alone; if its
	// credentials aren't set up yet, log and continue with a nil writer.
	var sh *sheets.Writer
	if cfg.GoogleSheetID != "" {
		sh, err = sheets.New(ctx, cfg)
		if err != nil {
			if !cfg.DevMode {
				return err
			}
			log.Printf("sheets disabled (dev): %v", err)
			sh = nil
		}
	}

	tg := telegram.NewClient(cfg.TelegramBotToken)
	pipe := pipeline.New(tg, ex, sh)
	disp := telegram.NewDispatcher(tg, cfg.AllowedChat, cfg.MaxPDFBytes, pipe.HandlePDF)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	if cfg.Transport == "webhook" {
		mux.Handle("/webhook", telegram.Webhook(disp, cfg.TelegramWebhookSecret))
	}
	if cfg.DevMode {
		mux.HandleFunc("/dev/extract", devExtractHandler(pipe, cfg.MaxPDFBytes))
		log.Println("dev mode: POST a PDF to /dev/extract (add ?dry=true to skip Sheets)")
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		log.Printf("listening on :%s (transport=%s, provider=%s)", cfg.Port, cfg.Transport, cfg.AIProvider)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	// Polling blocks here until shutdown; webhook mode just waits for a signal.
	if cfg.Transport == "polling" {
		if err := telegram.NewPoller(tg, disp).Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
	} else {
		<-ctx.Done()
	}

	log.Println("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
