package listeners

import (
	"context"
	"testing"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/events"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	cloudevents "github.com/cloudevents/sdk-go/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type callListenerRepositoryStub struct {
	deletedUserID entities.UserID
}

func (stub *callListenerRepositoryStub) Store(context.Context, *entities.Call) error { return nil }
func (stub *callListenerRepositoryStub) Load(context.Context, entities.UserID, string) (*entities.Call, error) {
	return nil, nil
}
func (stub *callListenerRepositoryStub) UpdateStatus(context.Context, entities.UserID, string, entities.CallStatus, *string) (*entities.Call, error) {
	return nil, nil
}
func (stub *callListenerRepositoryStub) Index(context.Context, entities.UserID, string, repositories.IndexParams) (*[]entities.Call, error) {
	calls := []entities.Call{}
	return &calls, nil
}
func (stub *callListenerRepositoryStub) DeleteAllForUser(_ context.Context, userID entities.UserID) error {
	stub.deletedUserID = userID
	return nil
}

func TestCallListenerDeletesCallsWhenUserAccountIsDeleted(t *testing.T) {
	logger := &noopListenerLogger{}
	tracer := telemetry.NewOtelLogger("test", logger)
	repository := &callListenerRepositoryStub{}
	service := services.NewCallService(logger, tracer, repository, nil)
	_, routes := NewCallListener(logger, tracer, service)

	event := cloudevents.NewEvent()
	event.SetID(uuid.NewString())
	event.SetSource("/v1/users")
	event.SetType(events.UserAccountDeleted)
	require.NoError(t, event.SetData(cloudevents.ApplicationJSON, events.UserAccountDeletedPayload{
		UserID:    entities.UserID("deleted-user"),
		UserEmail: "deleted@example.com",
		Timestamp: time.Now().UTC(),
	}))

	require.Contains(t, routes, events.UserAccountDeleted)
	require.NoError(t, routes[events.UserAccountDeleted](context.Background(), event))
	require.Equal(t, entities.UserID("deleted-user"), repository.deletedUserID)
}
