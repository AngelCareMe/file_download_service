package adapter

import (
	"context"
	"file_srv/internal/entity"
)

type TaskRepository interface {
	Save(ctx context.Context, task *entity.Task) error
	GetByID(ctx context.Context, id string) (*entity.Task, error)
	GetAll(ctx context.Context) ([]*entity.Task, error)
}
