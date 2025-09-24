package entity

import (
	"sync"
	"time"
)

type Status string

type Task struct {
	ID         string    `json:"id"`
	URLs       []string  `json:"urls"`
	Status     string    `json:"status"`
	Progress   float64   `json:"progress"`
	Downloaded []string  `json:"downloaded"`
	CreatedAt  time.Time `json:"created_at"`
	MU         sync.Mutex
}

func NewTask(id string, urls []string) *Task {
	return &Task{
		ID:        id,
		URLs:      urls,
		Status:    "pending",
		Progress:  0,
		CreatedAt: time.Now(),
	}
}
