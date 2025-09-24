package usecase

import (
	"context"
	"file_srv/internal/adapter"
	"file_srv/internal/entity"
	"file_srv/pkg/errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type TaskUsecase struct {
	repo        adapter.TaskRepository
	downloadDir string
	logger      *logrus.Logger
	shutdownCh  chan struct{}
	semaphore   chan struct{}
}

func NewTaskUsecase(
	repo adapter.TaskRepository,
	downloadDir string,
	logger *logrus.Logger,
) *TaskUsecase {
	os.MkdirAll(downloadDir, 0755)
	return &TaskUsecase{
		repo:        repo,
		downloadDir: downloadDir,
		logger:      logger,
		shutdownCh:  make(chan struct{}),
		semaphore:   make(chan struct{}, 5),
	}
}

func (u *TaskUsecase) CreateTask(ctx context.Context, urls []string) (string, error) {
	if len(urls) == 0 {
		u.logger.Warn("Empty URLs provided")
		return "", fmt.Errorf("URLs cannot be empty")
	}
	id := uuid.New().String()
	task := entity.NewTask(id, urls)
	err := u.repo.Save(context.Background(), task)
	if err != nil {
		u.logger.WithError(err).WithField("task_id", task.ID).Error("Failed to save new task")
		return "", err
	}
	u.logger.WithField("task_id", task.ID).Info("Task created, starting processing")
	go u.processTask(task)
	return id, nil
}

func (u *TaskUsecase) GetTaskStatus(ctx context.Context, id string) (*entity.Task, error) {
	if id == "" {
		return nil, errors.ErrInvalidTaskID
	}
	task, err := u.repo.GetByID(ctx, id)
	if err != nil {
		u.logger.WithError(err).WithField("task_id", id).Error("Failed to get task")
		return nil, err
	}
	return task, nil
}

func (u *TaskUsecase) Shutdown() {
	close(u.shutdownCh)
}

func (u *TaskUsecase) LoadAndResume(ctx context.Context) error {
	tasks, err := u.repo.GetAll(ctx)
	if err != nil {
		u.logger.WithError(err).Error("Failed to load tasks for resume")
		return err
	}
	for _, task := range tasks {
		if task.Status == "downloading" {
			u.logger.WithField("task_id", task.ID).Info("Resuming task processing")
			go u.processTask(task)
		}
	}
	return nil
}

func (u *TaskUsecase) processTask(task *entity.Task) {
	task.Status = "downloading"
	task.MU.Lock()
	if err := u.repo.Save(context.Background(), task); err != nil {
		u.logger.WithError(err).WithField("task_id", task.ID).Error("Failed to update task status")
		return
	}
	task.MU.Unlock()
	var wg sync.WaitGroup
	for _, url := range task.URLs {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			u.semaphore <- struct{}{}
			defer func() { <-u.semaphore }()
			err := u.downloadFile(task, url)
			if err != nil {
				u.logger.WithError(err).Warning("Dowload failed for URL")
			}
		}(url)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-u.shutdownCh:
		task.MU.Lock()
		task.Status = "error"
		u.repo.Save(context.Background(), task)
		task.MU.Unlock()
		return
	case <-time.After(5 * time.Minute):
		task.MU.Lock()
		task.Status = "error"
		u.repo.Save(context.Background(), task)
		task.MU.Unlock()
		return
	}

	task.MU.Lock()
	if task.Progress >= 100.0 {
		task.Status = "completed"
	} else {
		task.Status = "error"
	}
	u.repo.Save(context.Background(), task)
	task.MU.Unlock()
}

func (u *TaskUsecase) downloadFile(task *entity.Task, url string) error {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	contentType := resp.Header.Get("Content-Type")
	var ext string
	if parts := strings.Split(contentType, "/"); len(parts) == 2 {
		ext = parts[1]
	} else {
		ext = "bin"
	}

	filename := fmt.Sprintf("%s.%s", uuid.New().String(), ext)
	path := filepath.Join(u.downloadDir, task.ID, filename)
	os.MkdirAll(filepath.Dir(path), 0755)
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		os.Remove(path)
		return fmt.Errorf("failed to write to file: %w", err)
	}
	task.MU.Lock()
	task.Downloaded = append(task.Downloaded, path)
	task.Progress = float64(len(task.Downloaded)) / float64(len(task.URLs)) * 100
	if err := u.repo.Save(context.Background(), task); err != nil {
		return fmt.Errorf("failed to save progress: %w", err)
	}
	task.MU.Unlock()
	return nil
}
