package models

import "context"

type Base struct {
	Id int64 `json:"id"`
}

type BaseInput[T any] interface {
	GetAll(ctx context.Context) (*[]T, error)
	GetById(ctx context.Context, id int32) (*T, error)
	Create(ctx context.Context, entity *T) (int64, error)
	Update(ctx context.Context, entity *T, id int32) (*T, error)
	Delete(ctx context.Context, id int32) error
}

type BaseOutput[T any] interface {
	GetAll(ctx context.Context) (*[]T, error)
	Create(ctx context.Context, entity *T) (int64, error)
	Update(ctx context.Context, entity *T, id int32) (*T, error)
	Delete(ctx context.Context, id int32) error
}
