// Package ai asks a language model for game content. It exposes one
// small interface, so the provider can be swapped by config. Games never
// call it directly: the refill job and theme packs save its output in
// the database first.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Generator returns JSON text that matches schema (a JSON Schema
// subset: type, properties, items, required).
type Generator interface {
	Generate(ctx context.Context, prompt string, schema map[string]any) ([]byte, error)
}

// DefaultModel is used when DOST_AI_MODEL is not set.
const DefaultModel = "gemini-3.5-flash-lite"

// Gemini calls Google's Gemini API with plain HTTP (no SDK).
type Gemini struct {
	Key    string
	Model  string
	Client *http.Client
	// BaseURL is for tests; empty means Google's API.
	BaseURL string
}

// ErrAI is returned when the provider fails or replies badly.
var ErrAI = errors.New("ai request failed")

func (g Gemini) Generate(ctx context.Context, prompt string, schema map[string]any) ([]byte, error) {
	model := g.Model
	if model == "" {
		model = DefaultModel
	}
	base := g.BaseURL
	if base == "" {
		base = "https://generativelanguage.googleapis.com"
	}
	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: 90 * time.Second}
	}
	body, _ := json.Marshal(map[string]any{
		"contents": []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": prompt}}}},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"responseSchema":   schema,
			"temperature":      1.0,
		},
		"safetySettings": []any{
			map[string]any{"category": "HARM_CATEGORY_HARASSMENT", "threshold": "BLOCK_LOW_AND_ABOVE"},
			map[string]any{"category": "HARM_CATEGORY_HATE_SPEECH", "threshold": "BLOCK_LOW_AND_ABOVE"},
			map[string]any{"category": "HARM_CATEGORY_SEXUALLY_EXPLICIT", "threshold": "BLOCK_LOW_AND_ABOVE"},
			map[string]any{"category": "HARM_CATEGORY_DANGEROUS_CONTENT", "threshold": "BLOCK_LOW_AND_ABOVE"},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/v1beta/models/%s:generateContent", strings.TrimRight(base, "/"), model), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.Key) // header, so the key never shows in logged URLs
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAI, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &e)
		return nil, fmt.Errorf("%w: %d %s", ErrAI, resp.StatusCode, e.Error.Message)
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
			FinishReason string `json:"finishReason"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Candidates) == 0 || len(out.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("%w: empty reply", ErrAI)
	}
	var text strings.Builder
	for _, p := range out.Candidates[0].Content.Parts {
		text.WriteString(p.Text)
	}
	if !json.Valid([]byte(text.String())) {
		return nil, fmt.Errorf("%w: reply is not JSON (%s)", ErrAI, out.Candidates[0].FinishReason)
	}
	return []byte(text.String()), nil
}
