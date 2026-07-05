package telegram

import (
	"context"
	"log"
	"time"
)

// Poller receives updates by long-polling Telegram (getUpdates). It needs no
// public URL or inbound port - it only makes outbound calls - which suits an
// always-on VPS.
type Poller struct {
	client      *Client
	dispatcher  *Dispatcher
	pollTimeout int // seconds Telegram holds an idle long poll open
}

// NewPoller builds a Poller.
func NewPoller(client *Client, d *Dispatcher) *Poller {
	return &Poller{client: client, dispatcher: d, pollTimeout: 30}
}

// Run polls until ctx is cancelled. It first clears any registered webhook,
// since Telegram rejects getUpdates (409) while a webhook is set.
func (p *Poller) Run(ctx context.Context) error {
	if err := p.client.DeleteWebhook(ctx); err != nil {
		return err
	}
	log.Println("polling telegram for updates")

	var offset int64
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		updates, err := p.client.GetUpdates(ctx, offset, p.pollTimeout)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			// Transient error (network blip, Telegram 5xx). Back off and retry
			// rather than tight-looping.
			log.Printf("poll: %v", err)
			if !sleep(ctx, 3*time.Second) {
				return ctx.Err()
			}
			continue
		}

		for i := range updates {
			p.dispatcher.Handle(ctx, updates[i].Message)
			offset = updates[i].UpdateID + 1
		}
	}
}

// sleep waits for d or until ctx is cancelled. It reports whether the full
// duration elapsed (true) or ctx cancelled first (false).
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
