package services

import (
	"context"
	"github.com/tmc/langchaingo/llms/ollama"
)

func GenerateEmbeddings(ctx context.Context, documents []*Document) ([][]float32, error) {
	// Initialize the Ollama embedding model
	embedder, err := ollama.New(
		ollama.WithModel("nomic-embed-text"),
	)
	if err != nil {
		return nil, err
	}

	// Prepare texts for embedding
	texts := make([]string, len(documents))
	for i, doc := range documents {
		texts[i] = doc.Content
	}

	// Generate embeddings
	result, err := embedder.CreateEmbedding(ctx, texts)
	if err != nil {
		return nil, err
	}

	return result, nil
}
