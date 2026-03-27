package store

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"iam-auth/internal/core/store"
)

type GormRepo[T any] struct {
	db *gorm.DB
}

func NewGormRepo[T any](db *gorm.DB) store.Repository[T] {
	return &GormRepo[T]{db: db}
}

func (r *GormRepo[T]) Create(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

func (r *GormRepo[T]) GetByID(ctx context.Context, id string) (*T, error) {
	var entity T
	err := r.db.WithContext(ctx).First(&entity, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &entity, nil
}

func (r *GormRepo[T]) Delete(ctx context.Context, id string) error {
	var entity T
	return r.db.WithContext(ctx).Delete(&entity, "id = ?", id).Error
}

func (r *GormRepo[T]) List(ctx context.Context, filters map[string]any) ([]T, error) {
	var results []T
	query := r.db.WithContext(ctx)
	for k, v := range filters {
		query = query.Where(k, v)
	}
	err := query.Find(&results).Error
	return results, err
}
