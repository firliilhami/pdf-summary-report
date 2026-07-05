package telegram

import (
	"encoding/json"
	"net/http"
)

// Webhook returns an http.Handler for Telegram's setWebhook endpoint. It
// verifies the shared secret, then feeds the message through the Dispatcher.
// Processing runs synchronously within the request so it works on Cloud Run's
// scale-to-zero model (no background CPU after the response is sent).
func Webhook(d *Dispatcher, secret string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// Reject anyone who doesn't present our shared secret.
		if r.Header.Get("X-Telegram-Bot-Api-Secret-Token") != secret {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		var update Update
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		// Always ack 200 so Telegram doesn't retry; act only on valid PDFs.
		defer w.WriteHeader(http.StatusOK)

		d.Handle(r.Context(), update.Message)
	})
}
