package telegram

import (
	"context"
	"log"
	"strings"
)

// PDFHandler processes a PDF document that arrived in an allowed chat.
type PDFHandler func(ctx context.Context, chatID int64, doc Document)

// Dispatcher applies the message-level rules shared by both transports: the
// chat-ID allowlist, the PDF check, and the size cap. A valid PDF is handed to
// OnPDF; anything else gets a helpful reply (or is ignored).
type Dispatcher struct {
	client      *Client
	allowedChat func(int64) bool
	maxPDFBytes int64
	onPDF       PDFHandler
}

// NewDispatcher builds a Dispatcher.
func NewDispatcher(client *Client, allowedChat func(int64) bool, maxPDFBytes int64, onPDF PDFHandler) *Dispatcher {
	return &Dispatcher{client: client, allowedChat: allowedChat, maxPDFBytes: maxPDFBytes, onPDF: onPDF}
}

// Handle processes a single incoming message. It is transport-agnostic: the
// webhook handler and the poller both feed messages through here.
func (d *Dispatcher) Handle(ctx context.Context, msg *Message) {
	if msg == nil || !d.allowedChat(msg.Chat.ID) {
		return
	}

	doc := msg.Document
	if doc == nil || !isPDF(doc) {
		_ = d.client.SendMessage(ctx, msg.Chat.ID, "Please send a transaction statement as a PDF file.")
		return
	}
	if d.maxPDFBytes > 0 && doc.FileSize > d.maxPDFBytes {
		_ = d.client.SendMessage(ctx, msg.Chat.ID, "That PDF is too large to process.")
		return
	}

	log.Printf("received pdf %q (%d bytes) from chat %d", doc.FileName, doc.FileSize, msg.Chat.ID)
	d.onPDF(ctx, msg.Chat.ID, *doc)
}

func isPDF(doc *Document) bool {
	return doc.MimeType == "application/pdf" ||
		strings.HasSuffix(strings.ToLower(doc.FileName), ".pdf")
}
