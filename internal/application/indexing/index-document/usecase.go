package indexdocument

import (
	"context"
	"fmt"
	"log"
)

type UseCaseInterface interface {
	IndexDocument(ctx context.Context, id string, content string, metadata map[string]interface{}) error
}

type UseCase struct {
	// TODO: add dependencies (repo, vector generator, etc)
}

func New() UseCaseInterface {
	return &UseCase{}
}

func (uc *UseCase) IndexDocument(ctx context.Context, id string, content string, metadata map[string]interface{}) error {
	// TODO: implement indexing logic
	// This would typically:
	// 1. Generate vector embedding for content
	// 2. Store document in vector database
	// 3. Index metadata

	log.Printf("Indexing document: ID=%s, Content length=%d", id, len(content))

	// Simulate some processing
	if id == "" {
		return fmt.Errorf("document ID cannot be empty")
	}
	if content == "" {
		return fmt.Errorf("document content cannot be empty")
	}

	return nil
}
