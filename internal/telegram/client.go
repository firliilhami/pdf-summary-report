// Package telegram is a minimal Bot API client plus a webhook handler, scoped to
// exactly what this service needs: receive a PDF, download it, reply.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const apiBase = "https://api.telegram.org"

// Client talks to the Telegram Bot API.
type Client struct {
	token string
	http  *http.Client
}

// NewClient returns a Client for the given bot token.
func NewClient(token string) *Client {
	return &Client{
		token: token,
		http:  &http.Client{Timeout: 60 * time.Second},
	}
}

// Update is an incoming webhook payload (only the fields we use).
type Update struct {
	UpdateID int64    `json:"update_id"`
	Message  *Message `json:"message"`
}

// Message is a chat message (only the fields we use).
type Message struct {
	MessageID int64     `json:"message_id"`
	Chat      Chat      `json:"chat"`
	Document  *Document `json:"document"`
	Caption   string    `json:"caption"`
	Text      string    `json:"text"`
}

// Chat identifies the conversation a message belongs to.
type Chat struct {
	ID int64 `json:"id"`
}

// Document is an uploaded file attachment.
type Document struct {
	FileID   string `json:"file_id"`
	FileName string `json:"file_name"`
	MimeType string `json:"mime_type"`
	FileSize int64  `json:"file_size"`
}

type apiResponse struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
}

// GetFile resolves a file_id to a downloadable file path on Telegram's servers.
func (c *Client) GetFile(ctx context.Context, fileID string) (string, error) {
	var res struct {
		FilePath string `json:"file_path"`
	}
	if err := c.call(ctx, "getFile", url.Values{"file_id": {fileID}}, &res); err != nil {
		return "", err
	}
	return res.FilePath, nil
}

// DownloadFile fetches the bytes at a Telegram file path.
func (c *Client) DownloadFile(ctx context.Context, filePath string) ([]byte, error) {
	u := fmt.Sprintf("%s/file/bot%s/%s", apiBase, c.token, filePath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("telegram: download: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("telegram: download: status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// GetUpdates long-polls for new updates starting at offset. timeoutSecs is how
// long Telegram holds the connection open when there's nothing new. The HTTP
// timeout is kept above that so the long poll isn't cut short.
func (c *Client) GetUpdates(ctx context.Context, offset int64, timeoutSecs int) ([]Update, error) {
	form := url.Values{
		"offset":          {fmt.Sprintf("%d", offset)},
		"timeout":         {fmt.Sprintf("%d", timeoutSecs)},
		"allowed_updates": {`["message"]`},
	}
	var updates []Update
	if err := c.call(ctx, "getUpdates", form, &updates); err != nil {
		return nil, err
	}
	return updates, nil
}

// DeleteWebhook clears any registered webhook so getUpdates can be used.
// Telegram rejects long-polling with a 409 while a webhook is set.
func (c *Client) DeleteWebhook(ctx context.Context) error {
	return c.call(ctx, "deleteWebhook", url.Values{}, nil)
}

// SendMessage sends a plain-text message to a chat.
func (c *Client) SendMessage(ctx context.Context, chatID int64, text string) error {
	return c.call(ctx, "sendMessage", url.Values{
		"chat_id": {fmt.Sprintf("%d", chatID)},
		"text":    {text},
	}, nil)
}

func (c *Client) call(ctx context.Context, method string, form url.Values, out any) error {
	u := fmt.Sprintf("%s/bot%s/%s", apiBase, c.token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewBufferString(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("telegram: %s: %w", method, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("telegram: %s: read body: %w", method, err)
	}

	var ar apiResponse
	if err := json.Unmarshal(body, &ar); err != nil {
		return fmt.Errorf("telegram: %s: decode: %w", method, err)
	}
	if !ar.OK {
		return fmt.Errorf("telegram: %s: api error: %s", method, ar.Description)
	}
	if out != nil {
		if err := json.Unmarshal(ar.Result, out); err != nil {
			return fmt.Errorf("telegram: %s: decode result: %w", method, err)
		}
	}
	return nil
}
