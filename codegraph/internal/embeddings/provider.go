package embeddings

import "context"

// Embedder is the interface all embedding providers must satisfy.
// Adding a new provider is as simple as implementing this interface.
type Embedder interface {
	// Embed generates vectors for a batch of texts.
	Embed(ctx context.Context, texts []string) ([][]float32, error)

	// EmbedQuery generates a single vector for a natural language query.
	EmbedQuery(ctx context.Context, text string) ([]float32, error)

	// Name returns a human-readable identifier, e.g. "ollama/nomic-embed-text".
	Name() string

	// Dimension returns the size of the output vectors.
	Dimension() int

	// PreflightCheck verifies the provider is reachable and the model is available.
	// This is called before any embedding work begins so users get immediate,
	// actionable feedback if something is misconfigured.
	PreflightCheck(ctx context.Context) error
}
