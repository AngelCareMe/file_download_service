package handler

import (
	"file_srv/internal/usecase"
	"file_srv/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type TaskHandler struct {
	usecase usecase.TaskUsecase
	logger  *logrus.Logger
}

func NewTaskHandler(usecase usecase.TaskUsecase, logger *logrus.Logger) *TaskHandler {
	return &TaskHandler{
		usecase: usecase,
		logger:  logger,
	}
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req struct {
		URLs []string `json:"urls" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid request for create task")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.usecase.CreateTask(c.Request.Context(), req.URLs)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create task")
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.logger.WithField("task_id", id).Info("Task created via API")
	c.JSON(http.StatusOK, gin.H{"task_id": id})
}

func (h *TaskHandler) GetTaskStatus(c *gin.Context) {
	id := c.Param("task_id")
	task, err := h.usecase.GetTaskStatus(c.Request.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if err == errors.ErrTaskNotFound {
			status = http.StatusNotFound
		}
		h.logger.WithError(err).WithField("task_id", id).Warn("Failed to get task status")
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}
