package indexing

import "context"

// Document represents a document to be indexed
type Document struct {
	ID       string                 `json:"id"`
	Content  string                 `json:"content"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	Vector   []float64              `json:"vector,omitempty"`
}

// IndexRepositoryInterface defines the interface for index operations
type IndexRepositoryInterface interface {
	IndexDocument(ctx context.Context, doc *Document) error
	IndexDocuments(ctx context.Context, docs []*Document) error
	DeleteDocument(ctx context.Context, id string) error
	UpdateDocument(ctx context.Context, doc *Document) error
}

// IndexServiceInterface defines the interface for indexing service operations
type IndexServiceInterface interface {
	IndexDocument(ctx context.Context, doc *Document) error
	IndexDocuments(ctx context.Context, docs []*Document) error
	DeleteDocument(ctx context.Context, id string) error
	UpdateDocument(ctx context.Context, doc *Document) error
	GenerateVector(ctx context.Context, content string) ([]float64, error)
}
