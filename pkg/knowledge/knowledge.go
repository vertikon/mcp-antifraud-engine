// Package knowledge provides knowledge management types and interfaces for RAG
package knowledge

import (
	"context"
	"time"
)

// Document represents a document in the knowledge base
type Document struct {
	ID        string                 `json:"id"`
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// Embedding represents an embedding vector for a document
type Embedding struct {
	DocumentID string    `json:"document_id"`
	Vector     []float64 `json:"vector"`
	Dimension  int       `json:"dimension"`
	Model      string    `json:"model"`
	CreatedAt  time.Time `json:"created_at"`
}

// Index represents a searchable index for documents
type Index struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// SearchResult represents a search result from the knowledge base
type SearchResult struct {
	Document  *Document  `json:"document"`
	Score     float64    `json:"score"`
	Embedding *Embedding `json:"embedding,omitempty"`
}

// SearchOptions represents options for searching the knowledge base
type SearchOptions struct {
	Limit            int                    `json:"limit"`
	Threshold        float64                `json:"threshold"`
	Filter           map[string]interface{} `json:"filter,omitempty"`
	IncludeEmbedding bool                   `json:"include_embedding"`
}

// KnowledgeStore defines the interface for knowledge storage and retrieval
type KnowledgeStore interface {
	// AddDocument adds a document to the knowledge base
	AddDocument(ctx context.Context, doc *Document) error

	// GetDocument retrieves a document by ID
	GetDocument(ctx context.Context, id string) (*Document, error)

	// UpdateDocument updates an existing document
	UpdateDocument(ctx context.Context, doc *Document) error

	// DeleteDocument deletes a document by ID
	DeleteDocument(ctx context.Context, id string) error

	// ListDocuments lists all documents with optional filters
	ListDocuments(ctx context.Context, filters map[string]interface{}) ([]*Document, error)

	// AddEmbedding adds an embedding for a document
	AddEmbedding(ctx context.Context, embedding *Embedding) error

	// GetEmbedding retrieves an embedding by document ID
	GetEmbedding(ctx context.Context, documentID string) (*Embedding, error)

	// Search performs a vector similarity search
	Search(ctx context.Context, queryVector []float64, options *SearchOptions) ([]*SearchResult, error)

	// SearchByText performs a text-based search (requires embedding generation)
	SearchByText(ctx context.Context, query string, options *SearchOptions) ([]*SearchResult, error)
}

// Embedder defines the interface for generating embeddings
type Embedder interface {
	// Embed generates embeddings for text
	Embed(ctx context.Context, texts []string) ([][]float64, error)

	// EmbedSingle generates a single embedding for text
	EmbedSingle(ctx context.Context, text string) ([]float64, error)

	// Dimension returns the dimension of embeddings produced
	Dimension() int

	// Model returns the model name used for embeddings
	Model() string
}

// RAGPipeline represents a complete RAG (Retrieval-Augmented Generation) pipeline
type RAGPipeline struct {
	store    KnowledgeStore
	embedder Embedder
}

// NewRAGPipeline creates a new RAG pipeline
func NewRAGPipeline(store KnowledgeStore, embedder Embedder) *RAGPipeline {
	return &RAGPipeline{
		store:    store,
		embedder: embedder,
	}
}

// AddDocumentWithEmbedding adds a document and generates its embedding
func (p *RAGPipeline) AddDocumentWithEmbedding(ctx context.Context, doc *Document) error {
	// Add document
	if err := p.store.AddDocument(ctx, doc); err != nil {
		return err
	}

	// Generate embedding
	embedding, err := p.embedder.EmbedSingle(ctx, doc.Content)
	if err != nil {
		return err
	}

	// Add embedding
	emb := &Embedding{
		DocumentID: doc.ID,
		Vector:     embedding,
		Dimension:  p.embedder.Dimension(),
		Model:      p.embedder.Model(),
		CreatedAt:  time.Now(),
	}

	return p.store.AddEmbedding(ctx, emb)
}

// Retrieve retrieves relevant documents for a query
func (p *RAGPipeline) Retrieve(ctx context.Context, query string, options *SearchOptions) ([]*SearchResult, error) {
	if options == nil {
		options = &SearchOptions{
			Limit:     10,
			Threshold: 0.7,
		}
	}

	// Generate query embedding
	queryVector, err := p.embedder.EmbedSingle(ctx, query)
	if err != nil {
		return nil, err
	}

	// Perform vector search
	return p.store.Search(ctx, queryVector, options)
}

// RetrieveAndRank retrieves and ranks documents by relevance
func (p *RAGPipeline) RetrieveAndRank(ctx context.Context, query string, topK int) ([]*SearchResult, error) {
	options := &SearchOptions{
		Limit:     topK,
		Threshold: 0.0, // No threshold, return top K
	}

	results, err := p.Retrieve(ctx, query, options)
	if err != nil {
		return nil, err
	}

	// Results are already sorted by score (descending)
	return results, nil
}
