package errors

import "errors"

var (
	ErrTaskNotFound     = errors.New("task not found")
	ErrInvalidTaskID    = errors.New("invalid task ID")
	ErrDownloadFailed   = errors.New("download failed")
	ErrContextCancelled = errors.New("context cancelled")
)
