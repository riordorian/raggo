package batchindex

import (
	"context"
	"fmt"

	appindexdocument "rag/internal/application/indexing/index-document"
)

type UseCaseInterface interface {
	BatchIndex(ctx context.Context, documents []BatchDocument) error
}

type BatchDocument struct {
	ID       string
	Content  string
	Metadata map[string]interface{}
}

type UseCase struct {
	indexDocumentUC appindexdocument.UseCaseInterface
}

func New(indexDocumentUC appindexdocument.UseCaseInterface) UseCaseInterface {
	return &UseCase{
		indexDocumentUC: indexDocumentUC,
	}
}

func (uc *UseCase) BatchIndex(ctx context.Context, documents []BatchDocument) error {
	total := len(documents)
	if total == 0 {
		return nil
	}

	for i, doc := range documents {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Call IndexDocument for each document in the batch
		if err := uc.indexDocumentUC.IndexDocument(ctx, doc.ID, doc.Content, doc.Metadata); err != nil {
			return fmt.Errorf("failed to index document %s (index %d/%d): %w", doc.ID, i+1, total, err)
		}
	}

	return nil
}
