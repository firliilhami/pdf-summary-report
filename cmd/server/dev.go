package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/firliilhami/pdf-money-report/internal/model"
	"github.com/firliilhami/pdf-money-report/internal/pipeline"
)

// devExtractHandler serves the local test endpoint. POST a PDF (either as
// multipart form-data under the field "file", or as a raw request body) and it
// runs the same extract -> Sheets core the Telegram path uses, returning JSON.
// Append ?dry=true to extract only and leave the sheet untouched.
func devExtractHandler(pipe *pipeline.Pipeline, maxBytes int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "use POST"})
			return
		}

		pdf, err := readPDF(r, maxBytes)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		writeSheet := r.URL.Query().Get("dry") != "true"
		txns, counts, err := pipe.ProcessPDF(r.Context(), pdf, writeSheet)
		if err != nil {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
			return
		}

		writeJSON(w, http.StatusOK, extractResponse{
			Count:        len(txns),
			SheetWritten: counts != nil,
			PerMonth:     counts,
			Transactions: txns,
		})
	}
}

type extractResponse struct {
	Count        int                 `json:"count"`
	SheetWritten bool                `json:"sheet_written"`
	PerMonth     map[string]int      `json:"per_month,omitempty"`
	Transactions []model.Transaction `json:"transactions"`
}

func readPDF(r *http.Request, maxBytes int64) ([]byte, error) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		f, _, err := r.FormFile("file")
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return io.ReadAll(io.LimitReader(f, maxBytes))
	}
	return io.ReadAll(io.LimitReader(r.Body, maxBytes))
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
