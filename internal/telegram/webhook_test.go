package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestWebhook(called *bool) http.Handler {
	disp := NewDispatcher(
		NewClient("test-token"),
		func(id int64) bool { return id == 42 },
		1000,
		func(context.Context, int64, Document) { *called = true },
	)
	return Webhook(disp, "s3cr3t")
}

func post(h http.Handler, secret, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
	if secret != "" {
		req.Header.Set("X-Telegram-Bot-Api-Secret-Token", secret)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestWebhookRejectsBadSecret(t *testing.T) {
	var called bool
	rec := post(newTestWebhook(&called), "wrong", `{}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	if called {
		t.Fatal("handler ran despite bad secret")
	}
}

func TestWebhookIgnoresDisallowedChat(t *testing.T) {
	var called bool
	body := `{"message":{"chat":{"id":99},"document":{"file_id":"x","mime_type":"application/pdf"}}}`
	rec := post(newTestWebhook(&called), "s3cr3t", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if called {
		t.Fatal("handler ran for a disallowed chat")
	}
}

func TestWebhookAcceptsPDFFromAllowedChat(t *testing.T) {
	var called bool
	body := `{"message":{"chat":{"id":42},"document":{"file_id":"x","file_name":"stmt.pdf","mime_type":"application/pdf","file_size":10}}}`
	rec := post(newTestWebhook(&called), "s3cr3t", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !called {
		t.Fatal("handler did not run for a valid PDF")
	}
}

func TestIsPDF(t *testing.T) {
	if !isPDF(&Document{MimeType: "application/pdf"}) {
		t.Error("mime application/pdf should be PDF")
	}
	if !isPDF(&Document{FileName: "Statement.PDF"}) {
		t.Error(".PDF extension should be PDF")
	}
	if isPDF(&Document{FileName: "photo.jpg", MimeType: "image/jpeg"}) {
		t.Error("jpeg should not be PDF")
	}
}
