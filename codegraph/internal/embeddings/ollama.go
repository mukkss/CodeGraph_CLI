package embeddings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OllamaProvider implements Embedder using a local Ollama instance.
// It uses stdlib net/http with no additional Go module dependencies.
type OllamaProvider struct {
	baseURL   string
	model     string
	dimension int
	client    *http.Client
}

func NewOllamaProvider(baseURL, model string) *OllamaProvider {
	return &OllamaProvider{
		baseURL:   strings.TrimRight(baseURL, "/"),
		model:     model,
		dimension: 768, // nomic-embed-text default; updated dynamically after first call
		client:    &http.Client{Timeout: 90 * time.Second},
	}
}

func (o *OllamaProvider) Name() string   { return "ollama/" + o.model }
func (o *OllamaProvider) Dimension() int { return o.dimension }

// PreflightCheck verifies Ollama is running and the configured model is pulled.
// It is called once before any embedding work begins, giving the user fast,
// actionable feedback before wasting time building text for thousands of symbols.
func (o *OllamaProvider) PreflightCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.baseURL+"/api/tags", nil)
	if err != nil {
		return fmt.Errorf("failed to build request: %w", err)
	}

	resp, err := o.client.Do(req)
	if err != nil {
		return fmt.Errorf(
			"Ollama is not running or not reachable at %s\n"+
				"  → Start it with: ollama serve\n"+
				"  → Install from:   https://ollama.ai",
			o.baseURL,
		)
	}
	defer resp.Body.Close()

	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	json.NewDecoder(resp.Body).Decode(&payload)

	for _, m := range payload.Models {
		if strings.HasPrefix(m.Name, o.model) {
			return nil // model found
		}
	}

	return fmt.Errorf(
		"model %q is not available in Ollama\n"+
			"  → Pull it with: ollama pull %s",
		o.model, o.model,
	)
}

// Embed generates vectors for a batch of texts sequentially.
// Ollama's /api/embeddings endpoint accepts one prompt per request.
func (o *OllamaProvider) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	result := make([][]float32, len(texts))
	for i, text := range texts {
		vec, err := o.embedOne(ctx, text)
		if err != nil {
			return nil, err
		}
		result[i] = vec
	}
	return result, nil
}

// EmbedQuery embeds a single natural language query string.
func (o *OllamaProvider) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	return o.embedOne(ctx, text)
}

func (o *OllamaProvider) embedOne(ctx context.Context, text string) ([]float32, error) {
	body, _ := json.Marshal(map[string]string{
		"model":  o.model,
		"prompt": text,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/api/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to build embed request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.client.Do(req)
	if err != nil {
		if isConnRefused(err) {
			return nil, fmt.Errorf("Ollama is not running.\n  → Start it with: ollama serve")
		}
		if isTimeout(err) {
			return nil, fmt.Errorf("Ollama request timed out — try reducing batch_size in .codegraph/config.yaml")
		}
		return nil, fmt.Errorf("Ollama request failed: %w", err)
	}
	defer resp.Body.Close()

	rawBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Error string `json:"error"`
		}
		json.Unmarshal(rawBody, &errResp)

		if strings.Contains(strings.ToLower(errResp.Error), "model") {
			return nil, fmt.Errorf(
				"model %q not found in Ollama.\n  → Pull it with: ollama pull %s",
				o.model, o.model,
			)
		}
		return nil, fmt.Errorf("Ollama returned HTTP %d: %s", resp.StatusCode, errResp.Error)
	}

	var result struct {
		Embedding []float32 `json:"embedding"`
	}
	if err := json.Unmarshal(rawBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse Ollama embedding response: %w", err)
	}

	if len(result.Embedding) == 0 {
		return nil, fmt.Errorf("Ollama returned an empty embedding vector")
	}

	// Update dimension dynamically from first successful response
	o.dimension = len(result.Embedding)
	return result.Embedding, nil
}

func isConnRefused(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "connection refused") ||
		strings.Contains(err.Error(), "no connection could be made"))
}

func isTimeout(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "deadline exceeded") ||
		strings.Contains(err.Error(), "timeout"))
}
