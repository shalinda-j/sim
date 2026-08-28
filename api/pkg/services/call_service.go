package services

import (
	"context"
	"fmt"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"github.com/google/uuid"
)

// CallService is responsible for placing and tracking voice calls via the gateway phone
type CallService struct {
	logger     telemetry.Logger
	tracer     telemetry.Tracer
	repository repositories.CallRepository
	notifier   *PhoneNotificationService
}

// NewCallService creates a new instance of CallService
func NewCallService(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	repository repositories.CallRepository,
	notifier *PhoneNotificationService,
) *CallService {
	return &CallService{
		logger:     logger.WithService(fmt.Sprintf("%T", &CallService{})),
		tracer:     tracer,
		repository: repository,
		notifier:   notifier,
	}
}

// PlaceCallParams are parameters for placing a new call
type PlaceCallParams struct {
	UserID  entities.UserID
	Owner   string // the gateway phone number that will place the call
	Contact string // the destination phone number
	SIM     entities.SIM
}

// Place a new voice call by storing it and dispatching an FCM push to the owner phone.
func (service *CallService) Place(ctx context.Context, params *PlaceCallParams) (*entities.Call, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	call := &entities.Call{
		ID:        uuid.New(),
		UserID:    params.UserID,
		Owner:     params.Owner,
		Contact:   params.Contact,
		Status:    entities.CallStatusQueued,
		Direction: entities.CallDirectionOutgoing,
		SIM:       params.SIM,
	}
	if err := service.repository.Store(ctx, call); err != nil {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot store [%T] with ID [%s]", call, call.ID))
	}

	// Dispatch FCM data push with KEY_CALL_ID so the phone can fetch and place the call
	if err := service.notifier.SendCallRequest(ctx, call); err != nil {
		if _, updateErr := service.repository.UpdateStatus(ctx, params.UserID, call.ID.String(), entities.CallStatusFailed, strPtr("fcm_dispatch_failed")); updateErr != nil {
			service.logger.Error(updateErr)
		}
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot dispatch call request for call [%s]", call.ID))
	}

	service.logger.Info(fmt.Sprintf("[%T] call with ID [%s] queued from owner [%s] to contact [%s]", service, call.ID, params.Owner, params.Contact))
	return call, nil
}

// UpdateStatus transitions the state of a call as reported by the gateway phone.
func (service *CallService) UpdateStatus(ctx context.Context, userID entities.UserID, callID string, status entities.CallStatus, errorCode *string) (*entities.Call, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	current, err := service.repository.Load(ctx, userID, callID)
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, err)
	}
	if !current.Status.CanTransitionTo(status) {
		return nil, service.tracer.WrapErrorSpan(span, stacktrace.NewErrorWithCodef(
			repositories.ErrCodeInvalidCallTransition,
			"call [%s] cannot transition from [%s] to [%s]",
			callID,
			current.Status,
			status,
		))
	}

	call, err := service.repository.UpdateStatus(ctx, userID, callID, status, errorCode)
	if err != nil {
		return nil, service.tracer.WrapErrorSpan(span, err)
	}
	service.logger.Info(fmt.Sprintf("[%T] call [%s] transitioned to [%s] at [%s]", service, callID, status, time.Now().UTC()))
	return call, nil
}

// DeleteAllForUser deletes all calls for a user.
func (service *CallService) DeleteAllForUser(ctx context.Context, userID entities.UserID) error {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()

	if err := service.repository.DeleteAllForUser(ctx, userID); err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "could not delete all [entities.Call] for user with ID [%s]", userID))
	}
	return nil
}

// Get loads a single call.
func (service *CallService) Get(ctx context.Context, userID entities.UserID, callID string) (*entities.Call, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()
	return service.repository.Load(ctx, userID, callID)
}

// Index lists calls of an owner phone.
func (service *CallService) Index(ctx context.Context, userID entities.UserID, owner string, params repositories.IndexParams) (*[]entities.Call, error) {
	ctx, span := service.tracer.Start(ctx)
	defer span.End()
	return service.repository.Index(ctx, userID, owner, params)
}

func strPtr(value string) *string { return &value }
