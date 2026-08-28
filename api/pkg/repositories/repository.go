package repositories

import (
	"time"

	"github.com/NdoleStudio/stacktrace"
)

// IndexParams parameters for indexing a database table
type IndexParams struct {
	Skip           int    `json:"skip"`
	SortBy         string `json:"sort"`
	SortDescending bool   `json:"sort_descending"`
	Query          string `json:"query"`
	Limit          int    `json:"take"`
}

const (
	// ErrCodeNotFound is thrown when an entity does not exist in storage
	ErrCodeNotFound = stacktrace.ErrorCode(1000)
	// ErrCodeInvalidCallTransition is thrown for stale or backwards call events
	ErrCodeInvalidCallTransition = stacktrace.ErrorCode(1001)

	dbOperationDuration = 5 * time.Second
)
