package repositories

import (
	"context"

	"github.com/NdoleStudio/httpsms/pkg/entities"
)

// CallRepository loads and persists an entities.Call
type CallRepository interface {
	// Store a new entities.Call
	Store(ctx context.Context, call *entities.Call) error

	// Load a call by ID and user
	Load(ctx context.Context, userID entities.UserID, callID string) (*entities.Call, error)

	// Update the status of a call
	UpdateStatus(ctx context.Context, userID entities.UserID, callID string, status entities.CallStatus, errorCode *string) (*entities.Call, error)

	// Index calls of an owner
	Index(ctx context.Context, userID entities.UserID, owner string, params IndexParams) (*[]entities.Call, error)

	// DeleteAllForUser deletes all entities.Call for a user
	DeleteAllForUser(ctx context.Context, userID entities.UserID) error
}
