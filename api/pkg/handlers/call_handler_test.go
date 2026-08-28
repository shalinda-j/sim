package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"firebase.google.com/go/messaging"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/middlewares"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/httpsms/pkg/validators"
	"github.com/NdoleStudio/stacktrace"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type callHandlerCallRepositoryStub struct {
	call    *entities.Call
	loadErr error
}

func (stub *callHandlerCallRepositoryStub) Store(_ context.Context, call *entities.Call) error {
	stub.call = call
	return nil
}

func (stub *callHandlerCallRepositoryStub) Load(_ context.Context, _ entities.UserID, _ string) (*entities.Call, error) {
	if stub.loadErr != nil {
		return nil, stub.loadErr
	}
	return stub.call, nil
}

func (stub *callHandlerCallRepositoryStub) UpdateStatus(_ context.Context, _ entities.UserID, _ string, status entities.CallStatus, errorCode *string) (*entities.Call, error) {
	stub.call.Status = status
	stub.call.ErrorCode = errorCode
	return stub.call, nil
}

func (stub *callHandlerCallRepositoryStub) Index(_ context.Context, _ entities.UserID, _ string, _ repositories.IndexParams) (*[]entities.Call, error) {
	return &[]entities.Call{}, nil
}

func (stub *callHandlerCallRepositoryStub) DeleteAllForUser(_ context.Context, _ entities.UserID) error {
	return nil
}

type callHandlerMissingPhoneRepositoryStub struct {
	phone *entities.Phone
}

func (stub *callHandlerMissingPhoneRepositoryStub) Save(_ context.Context, _ *entities.Phone) error {
	return nil
}

func (stub *callHandlerMissingPhoneRepositoryStub) Index(_ context.Context, _ entities.UserID, _ repositories.IndexParams) (*[]entities.Phone, error) {
	return &[]entities.Phone{}, nil
}

func (stub *callHandlerMissingPhoneRepositoryStub) Load(_ context.Context, _ entities.UserID, _ string) (*entities.Phone, error) {
	if stub.phone != nil {
		return stub.phone, nil
	}
	return nil, stacktrace.PropagateWithCodef(gorm.ErrRecordNotFound, repositories.ErrCodeNotFound, "phone not found")
}

func (stub *callHandlerMissingPhoneRepositoryStub) LoadByID(_ context.Context, _ entities.UserID, _ uuid.UUID) (*entities.Phone, error) {
	return nil, stacktrace.PropagateWithCodef(gorm.ErrRecordNotFound, repositories.ErrCodeNotFound, "phone not found")
}

func (stub *callHandlerMissingPhoneRepositoryStub) Delete(_ context.Context, _ entities.UserID, _ uuid.UUID) error {
	return nil
}

func (stub *callHandlerMissingPhoneRepositoryStub) NullifyScheduleID(_ context.Context, _ entities.UserID, _ uuid.UUID) error {
	return nil
}

func (stub *callHandlerMissingPhoneRepositoryStub) DeleteAllForUser(_ context.Context, _ entities.UserID) error {
	return nil
}

type callHandlerFCMSpy struct {
	callCount int
}

func (spy *callHandlerFCMSpy) Send(_ context.Context, _ *messaging.Message) (string, error) {
	spy.callCount++
	return "message-id", nil
}

func TestCallHandlerCreate_RejectsUnsafeDialStrings(t *testing.T) {
	logger := &messageThreadHandlerNoopLogger{}
	tracer := telemetry.NewOtelLogger("test", logger)
	callRepository := &callHandlerCallRepositoryStub{}
	service := services.NewCallService(logger, tracer, callRepository, nil)
	handler := NewCallHandler(logger, tracer, service, validators.NewCallHandlerValidator())

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(middlewares.ContextKeyAuthUserID, entities.AuthContext{ID: entities.UserID("user-id"), Email: "user@example.com"})
		return c.Next()
	})
	handler.RegisterRoutes(app)

	req := httptest.NewRequest(http.MethodPost, "/v1/calls", bytes.NewBufferString(`{"owner":"+12025550123","contact":"*123#","sim":"SIM1"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})

	require.NoError(t, err)
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	require.Nil(t, callRepository.call)
}

func TestCallHandlerCreate_ReturnsNotFoundWhenGatewayPhoneIsMissing(t *testing.T) {
	logger := &messageThreadHandlerNoopLogger{}
	tracer := telemetry.NewOtelLogger("test", logger)
	callRepository := &callHandlerCallRepositoryStub{}
	notifier := services.NewNotificationService(logger, tracer, nil, &callHandlerMissingPhoneRepositoryStub{}, nil, nil, nil)
	service := services.NewCallService(logger, tracer, callRepository, notifier)
	handler := NewCallHandler(logger, tracer, service, validators.NewCallHandlerValidator())

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(middlewares.ContextKeyAuthUserID, entities.AuthContext{ID: entities.UserID("user-id"), Email: "user@example.com"})
		return c.Next()
	})
	handler.RegisterRoutes(app)

	req := httptest.NewRequest(http.MethodPost, "/v1/calls", bytes.NewBufferString(`{"owner":"+12025550123","contact":"+12025550124","sim":"SIM1"}`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})

	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)

	var payload struct {
		Message string `json:"message"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&payload))
	require.Equal(t, "gateway phone [+12025550123] is not registered", payload.Message)
	require.NotNil(t, callRepository.call)
	require.Equal(t, entities.CallStatus(entities.CallStatusFailed), callRepository.call.Status)
	require.Equal(t, "fcm_dispatch_failed", *callRepository.call.ErrorCode)
}

func TestCallHandlerPostEvent_RejectsPhoneKeyWithoutAccessToCallOwner(t *testing.T) {
	logger := &messageThreadHandlerNoopLogger{}
	tracer := telemetry.NewOtelLogger("test", logger)
	callRepository := &callHandlerCallRepositoryStub{call: &entities.Call{
		ID:     uuid.New(),
		UserID: entities.UserID("user-id"),
		Owner:  "+12025550123",
		Status: entities.CallStatusQueued,
	}}
	service := services.NewCallService(logger, tracer, callRepository, nil)
	handler := NewCallHandler(logger, tracer, service, validators.NewCallHandlerValidator())
	phoneAPIKeyID := uuid.New()

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(middlewares.ContextKeyAuthUserID, entities.AuthContext{
			ID:            entities.UserID("user-id"),
			Email:         "user@example.com",
			PhoneAPIKeyID: &phoneAPIKeyID,
			PhoneNumbers:  []string{"+12025550999"},
		})
		return c.Next()
	})
	handler.RegisterPhoneAPIKeyRoutes(app)

	req := httptest.NewRequest(
		http.MethodPost,
		"/v1/calls/"+callRepository.call.ID.String()+"/events",
		bytes.NewBufferString(`{"status":"dialing","timestamp":"2026-08-27T08:00:00Z"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})

	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	require.Equal(t, entities.CallStatus(entities.CallStatusQueued), callRepository.call.Status)
}

func TestCallHandlerPostEvent_RejectsDurationSeconds(t *testing.T) {
	logger := &messageThreadHandlerNoopLogger{}
	tracer := telemetry.NewOtelLogger("test", logger)
	callRepository := &callHandlerCallRepositoryStub{call: &entities.Call{
		ID:     uuid.New(),
		UserID: entities.UserID("user-id"),
		Owner:  "+120****0123",
		Status: entities.CallStatusDialing,
	}}
	service := services.NewCallService(logger, tracer, callRepository, nil)
	handler := NewCallHandler(logger, tracer, service, validators.NewCallHandlerValidator())
	phoneAPIKeyID := uuid.New()

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(middlewares.ContextKeyAuthUserID, entities.AuthContext{
			ID:            entities.UserID("user-id"),
			Email:         "user@example.com",
			PhoneAPIKeyID: &phoneAPIKeyID,
			PhoneNumbers:  []string{"+120****0123"},
		})
		return c.Next()
	})
	handler.RegisterPhoneAPIKeyRoutes(app)

	req := httptest.NewRequest(
		http.MethodPost,
		"/v1/calls/"+callRepository.call.ID.String()+"/events",
		bytes.NewBufferString(`{"status":"completed","duration_seconds":42,"timestamp":"2026-08-27T08:00:00Z"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})

	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	require.Equal(t, entities.CallStatus(entities.CallStatusDialing), callRepository.call.Status)
}

func TestCallHandlerPostEvent_RejectsNonCoarseStatuses(t *testing.T) {
	for _, status := range []string{"queued", "ringing", "answered", "hangup-requested"} {
		t.Run(status, func(t *testing.T) {
			logger := &messageThreadHandlerNoopLogger{}
			tracer := telemetry.NewOtelLogger("test", logger)
			callRepository := &callHandlerCallRepositoryStub{call: &entities.Call{
				ID:     uuid.New(),
				UserID: entities.UserID("user-id"),
				Owner:  "+120****0123",
				Status: entities.CallStatusDialing,
			}}
			service := services.NewCallService(logger, tracer, callRepository, nil)
			handler := NewCallHandler(logger, tracer, service, validators.NewCallHandlerValidator())

			app := fiber.New()
			app.Use(func(c fiber.Ctx) error {
				c.Locals(middlewares.ContextKeyAuthUserID, entities.AuthContext{
					ID:           entities.UserID("user-id"),
					Email:        "user@example.com",
					PhoneNumbers: []string{"+120****0123"},
				})
				return c.Next()
			})
			handler.RegisterPhoneAPIKeyRoutes(app)

			req := httptest.NewRequest(
				http.MethodPost,
				"/v1/calls/"+callRepository.call.ID.String()+"/events",
				bytes.NewBufferString(`{"status":"`+status+`","timestamp":"2026-08-27T08:00:00Z"}`),
			)
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})

			require.NoError(t, err)
			require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
			require.Equal(t, entities.CallStatus(entities.CallStatusDialing), callRepository.call.Status)
		})
	}
}

func TestCallHandlerPostEvent_RejectsTerminalStateReversal(t *testing.T) {
	logger := &messageThreadHandlerNoopLogger{}
	tracer := telemetry.NewOtelLogger("test", logger)
	callRepository := &callHandlerCallRepositoryStub{call: &entities.Call{
		ID:     uuid.New(),
		UserID: entities.UserID("user-id"),
		Owner:  "+120****0123",
		Status: entities.CallStatusCompleted,
	}}
	service := services.NewCallService(logger, tracer, callRepository, nil)
	handler := NewCallHandler(logger, tracer, service, validators.NewCallHandlerValidator())

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(middlewares.ContextKeyAuthUserID, entities.AuthContext{
			ID:    entities.UserID("user-id"),
			Email: "user@example.com",
		})
		return c.Next()
	})
	handler.RegisterPhoneAPIKeyRoutes(app)

	req := httptest.NewRequest(
		http.MethodPost,
		"/v1/calls/"+callRepository.call.ID.String()+"/events",
		bytes.NewBufferString(`{"status":"dialing","timestamp":"2026-08-27T08:00:00Z"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})

	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, resp.StatusCode)
	require.Equal(t, entities.CallStatus(entities.CallStatusCompleted), callRepository.call.Status)
}

func TestCallHandlerHangup_IsDisabledWithoutNotificationOrStateChange(t *testing.T) {
	logger := &messageThreadHandlerNoopLogger{}
	tracer := telemetry.NewOtelLogger("test", logger)
	call := &entities.Call{
		ID:     uuid.New(),
		UserID: entities.UserID("user-id"),
		Owner:  "+12025550123",
		Status: entities.CallStatusDialing,
	}
	callRepository := &callHandlerCallRepositoryStub{call: call}
	token := "fcm-token"
	fcmSpy := &callHandlerFCMSpy{}
	phoneRepository := &callHandlerMissingPhoneRepositoryStub{phone: &entities.Phone{
		UserID:      call.UserID,
		PhoneNumber: call.Owner,
		FcmToken:    &token,
	}}
	notifier := services.NewNotificationService(logger, tracer, fcmSpy, phoneRepository, nil, nil, nil)
	service := services.NewCallService(logger, tracer, callRepository, notifier)
	handler := NewCallHandler(logger, tracer, service, validators.NewCallHandlerValidator())

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(middlewares.ContextKeyAuthUserID, entities.AuthContext{ID: call.UserID, Email: "user@example.com"})
		return c.Next()
	})
	handler.RegisterRoutes(app)

	req := httptest.NewRequest(http.MethodPost, "/v1/calls/"+call.ID.String()+"/hangup", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})

	require.NoError(t, err)
	require.Equal(t, http.StatusNotImplemented, resp.StatusCode)
	require.Zero(t, fcmSpy.callCount)
	require.Equal(t, entities.CallStatus(entities.CallStatusDialing), callRepository.call.Status)
}

func TestCallHandlerGet_ReturnsInternalErrorForStorageFailure(t *testing.T) {
	logger := &messageThreadHandlerNoopLogger{}
	tracer := telemetry.NewOtelLogger("test", logger)
	callRepository := &callHandlerCallRepositoryStub{loadErr: stacktrace.NewErrorf("database unavailable")}
	service := services.NewCallService(logger, tracer, callRepository, nil)
	handler := NewCallHandler(logger, tracer, service, validators.NewCallHandlerValidator())

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(middlewares.ContextKeyAuthUserID, entities.AuthContext{
			ID:    entities.UserID("user-id"),
			Email: "user@example.com",
		})
		return c.Next()
	})
	handler.RegisterRoutes(app)

	req := httptest.NewRequest(http.MethodGet, "/v1/calls/"+uuid.NewString(), nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: time.Second})

	require.NoError(t, err)
	require.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}
