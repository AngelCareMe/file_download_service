package adapter

import (
	"context"
	"encoding/json"
	"file_srv/internal/entity"
	"file_srv/pkg/errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/sirupsen/logrus"
)

type fileTaskRepository struct {
	dataDir string
	logger  *logrus.Logger
}

func NewFileTaskRepository(dataDir string, logger *logrus.Logger) *fileTaskRepository {
	os.Mkdir(dataDir, 0755)
	return &fileTaskRepository{
		dataDir: dataDir,
		logger:  logger,
	}
}

func (r *fileTaskRepository) Save(ctx context.Context, task *entity.Task) error {
	select {
	case <-ctx.Done():
		r.logger.Warn("Save cancelled context")
		return errors.ErrContextCancelled
	default:
	}

	filePath := filepath.Join(r.dataDir, task.ID+".json")
	file, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		r.logger.WithError(err).WithField("task_id", task.ID).Error("Failed to open file for save")
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if err := encoder.Encode(task); err != nil {
		r.logger.WithError(err).WithField("task_id", task.ID).Error("Failed to encode task to JSON")
		return err
	}
	r.logger.WithField("task_id", task.ID).Debug("Task saved")
	return nil
}

func (r *fileTaskRepository) GetByID(ctx context.Context, id string) (*entity.Task, error) {
	select {
	case <-ctx.Done():
		r.logger.Warn("GetByID cancelled context")
		return nil, errors.ErrContextCancelled
	default:
	}
	filePath := filepath.Join(r.dataDir, id+".json")
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			r.logger.WithField("task_id", id).Warn("Task not found")
			return nil, errors.ErrTaskNotFound
		}
		r.logger.WithError(err).WithField("task_id", id).Error("Failed open file")
		return nil, err
	}
	defer file.Close()

	var task entity.Task
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&task); err != nil {
		r.logger.WithError(err).WithField("tash_id", id).Error("Failed to decode task")
		return nil, err
	}
	r.logger.WithField("task_id", id).Debug("Task retrieved")
	return &task, nil
}

func (r *fileTaskRepository) GetAll(ctx context.Context) ([]*entity.Task, error) {
	select {
	case <-ctx.Done():
		r.logger.Warn("GetAll cancelled context")
		return nil, errors.ErrContextCancelled
	default:
	}

	var tasks []*entity.Task
	err := filepath.WalkDir(r.dataDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".json" {
			return err
		}
		id := filepath.Base(path[:len(path)-5])
		task, getErr := r.GetByID(ctx, id)
		if getErr != nil {
			r.logger.WithError(err).WithField("path", path).Warn("Skipping invalid task file")
			return nil
		}
		tasks = append(tasks, task)
		return nil
	})
	if err != nil {
		r.logger.WithError(err).Error("Failed to walk data dir")
		return nil, err
	}
	r.logger.WithField("count", len(tasks)).Debug("Retrieved all tasks")
	return tasks, nil
}
