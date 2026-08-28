package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/stacktrace"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// gormCallRepository is responsible for persisting entities.Call
type gormCallRepository struct {
	logger telemetry.Logger
	tracer telemetry.Tracer
	db     *gorm.DB
}

// NewGormCallRepository creates the GORM version of the CallRepository
func NewGormCallRepository(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	db *gorm.DB,
) CallRepository {
	return &gormCallRepository{
		logger: logger.WithService(fmt.Sprintf("%T", &gormCallRepository{})),
		tracer: tracer,
		db:     db,
	}
}

// Store a new entities.Call
func (repository *gormCallRepository) Store(ctx context.Context, call *entities.Call) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	call.CreatedAt = time.Now().UTC()
	call.UpdatedAt = call.CreatedAt

	if err := repository.db.WithContext(ctx).Create(call).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot store [%T] with ID [%s]", call, call.ID))
	}
	return nil
}

// Load a call by ID and user
func (repository *gormCallRepository) Load(ctx context.Context, userID entities.UserID, callID string) (*entities.Call, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	var call entities.Call
	if err := repository.db.WithContext(ctx).Where("id = ? AND user_id = ?", callID, userID).First(&call).Error; err != nil {
		msg := fmt.Sprintf("cannot load [%T] with ID [%s] for user with ID [%s]", call, callID, userID)
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.PropagateWithCode(err, ErrCodeNotFound, "%s", msg))
	}
	return &call, nil
}

// UpdateStatus updates the status of a call
func (repository *gormCallRepository) UpdateStatus(ctx context.Context, userID entities.UserID, callID string, status entities.CallStatus, errorCode *string) (*entities.Call, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	var call entities.Call
	err := repository.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", callID, userID).First(&call).Error; err != nil {
			return stacktrace.Propagatef(err, "cannot load [%T] with ID [%s]", call, callID)
		}
		if !call.Status.CanTransitionTo(status) {
			return stacktrace.NewErrorWithCodef(
				ErrCodeInvalidCallTransition,
				"call [%s] cannot transition from [%s] to [%s]",
				callID,
				call.Status,
				status,
			)
		}
		call.Status = status
		call.ErrorCode = errorCode
		call.UpdatedAt = time.Now().UTC()
		return tx.Save(&call).Error
	})
	if err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot update status of [%T] with ID [%s] to [%s]", call, callID, status))
	}
	return &call, nil
}

// Index calls of an owner
func (repository *gormCallRepository) Index(ctx context.Context, userID entities.UserID, owner string, params IndexParams) (*[]entities.Call, error) {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	calls := new([]entities.Call)
	stmt := repository.db.WithContext(ctx).Where("user_id = ?", userID)
	if owner != "" {
		stmt = stmt.Where("owner = ?", owner)
	}
	sortOrder := "created_at DESC"
	if !params.SortDescending {
		sortOrder = "created_at ASC"
	}
	limit := params.Limit
	if limit <= 0 || limit > 20 {
		limit = 20
	}
	if err := stmt.Order(sortOrder).Offset(params.Skip).Limit(limit).Find(calls).Error; err != nil {
		return nil, repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load [%T]s for user with ID [%s]", calls, userID))
	}
	return calls, nil
}

// DeleteAllForUser deletes all calls of a user
func (repository *gormCallRepository) DeleteAllForUser(ctx context.Context, userID entities.UserID) error {
	ctx, span := repository.tracer.Start(ctx)
	defer span.End()

	if err := repository.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entities.Call{}).Error; err != nil {
		return repository.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot delete all [%T] for user with ID [%s]", &entities.Call{}, userID))
	}
	return nil
}
