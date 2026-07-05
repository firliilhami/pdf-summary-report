package extractor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/firliilhami/pdf-money-report/internal/model"
	"google.golang.org/genai"
)

type geminiExtractor struct {
	client *genai.Client
	model  string
}

func newGemini(ctx context.Context, apiKey, modelName string) (*geminiExtractor, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("gemini: new client: %w", err)
	}
	return &geminiExtractor{client: client, model: modelName}, nil
}

// transactionSchema pins the model's JSON output to the Transaction shape so we
// can unmarshal without defensive parsing.
var transactionSchema = &genai.Schema{
	Type: genai.TypeArray,
	Items: &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"date":        {Type: genai.TypeString},
			"category":    {Type: genai.TypeString},
			"description": {Type: genai.TypeString},
			"amount":      {Type: genai.TypeNumber},
		},
		Required: []string{"date", "category", "description", "amount"},
	},
}

func (g *geminiExtractor) Extract(ctx context.Context, pdf []byte) ([]model.Transaction, error) {
	contents := []*genai.Content{
		genai.NewContentFromParts([]*genai.Part{
			genai.NewPartFromBytes(pdf, "application/pdf"),
			genai.NewPartFromText(extractPrompt),
		}, genai.RoleUser),
	}

	resp, err := g.client.Models.GenerateContent(ctx, g.model, contents, &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseSchema:   transactionSchema,
	})
	if err != nil {
		return nil, fmt.Errorf("gemini: generate content: %w", err)
	}

	raw := resp.Text()
	if raw == "" {
		return nil, fmt.Errorf("gemini: empty response")
	}

	var txns []model.Transaction
	if err := json.Unmarshal([]byte(raw), &txns); err != nil {
		return nil, fmt.Errorf("gemini: parse response %q: %w", raw, err)
	}
	return txns, nil
}
