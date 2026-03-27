package store

import (
	"context"
)

// Repository is a generic interface for any storage implementation.
type Repository[T any] interface {
	Create(ctx context.Context, entity *T) error
	GetByID(ctx context.Context, id string) (*T, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filters map[string]any) ([]T, error)
}
