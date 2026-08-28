package handlers

import (
	"fmt"
	"strconv"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/repositories"
	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/NdoleStudio/httpsms/pkg/telemetry"
	"github.com/NdoleStudio/httpsms/pkg/validators"
	"github.com/NdoleStudio/stacktrace"
	"github.com/gofiber/fiber/v3"
)

// CallHandler handles voice call http requests.
type CallHandler struct {
	handler
	logger    telemetry.Logger
	tracer    telemetry.Tracer
	service   *services.CallService
	validator *validators.CallHandlerValidator
}

// NewCallHandler creates a new CallHandler
func NewCallHandler(
	logger telemetry.Logger,
	tracer telemetry.Tracer,
	service *services.CallService,
	validator *validators.CallHandlerValidator,
) (h *CallHandler) {
	return &CallHandler{
		logger:    logger.WithService(fmt.Sprintf("%T", h)),
		tracer:    tracer,
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers the user-facing routes for the CallHandler (authenticated with the user API key).
func (h *CallHandler) RegisterRoutes(router fiber.Router, middlewares ...fiber.Handler) {
	h.register(router, "POST", "/v1/calls", middlewares, h.Create)
	h.register(router, "GET", "/v1/calls", middlewares, h.Index)
	h.register(router, "GET", "/v1/calls/:callID", middlewares, h.Get)
	h.register(router, "POST", "/v1/calls/:callID/hangup", middlewares, h.Hangup)
}

// RegisterPhoneAPIKeyRoutes registers routes used by the gateway phone (phone API key).
func (h *CallHandler) RegisterPhoneAPIKeyRoutes(router fiber.Router, middlewares ...fiber.Handler) {
	h.register(router, "POST", "/v1/calls/:callID/events", middlewares, h.PostEvent)
}

// Create is retained for future voice-call protocol development; its routes are disabled.
func (h *CallHandler) Create(c fiber.Ctx) error {
	ctx, span := h.tracer.StartFromFiberCtx(c)
	defer span.End()

	ctxLogger := h.tracer.CtxLogger(h.logger, span)

	var request requests.CallCreate
	if err := c.Bind().Body(&request); err != nil {
		ctxLogger.Warn(stacktrace.Propagatef(err, "cannot marshall [%s] into %T", c.Body(), request))
		return h.responseBadRequest(c, err)
	}
	if errors := h.validator.ValidateCreate(ctx, request); len(errors) != 0 {
		return h.responseUnprocessableEntity(c, errors, "validation errors while placing call")
	}
	request = *request.Sanitize()

	call, err := h.service.Place(ctx, request.ToPlaceCallParams(h.userIDFomContext(c)))
	if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
		return h.responseNotFound(c, fmt.Sprintf("gateway phone [%s] is not registered", request.Owner))
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagate(err, "cannot place call"))
		return h.responseInternalServerError(c)
	}
	return h.responseCreated(c, "call queued for placement", call)
}

// Index is retained for future voice-call protocol development; its routes are disabled.
func (h *CallHandler) Index(c fiber.Ctx) error {
	ctx, span := h.tracer.StartFromFiberCtx(c)
	defer span.End()

	calls, err := h.service.Index(ctx, h.userIDFomContext(c), c.Query("owner"), repositories.IndexParams{
		Skip:           parseIntOr(c.Query("skip"), 0),
		Limit:          parseIntOr(c.Query("limit"), 20),
		SortDescending: true,
	})
	if err != nil {
		return h.responseInternalServerError(c)
	}
	return h.responseOK(c, fmt.Sprintf("fetched %s", h.pluralize("call", len(*calls))), calls)
}

// Get is retained for future voice-call protocol development; its routes are disabled.
func (h *CallHandler) Get(c fiber.Ctx) error {
	ctx, span := h.tracer.StartFromFiberCtx(c)
	defer span.End()

	call, err := h.service.Get(ctx, h.userIDFomContext(c), c.Params("callID"))
	if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
		return h.responseNotFound(c, fmt.Sprintf("call with id [%s] not found", c.Params("callID")))
	}
	if err != nil {
		return h.responseInternalServerError(c)
	}
	return h.responseOK(c, "call fetched successfully", call)
}

// Hangup is retained for future voice-call protocol development; its routes are disabled.
func (h *CallHandler) Hangup(c fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
		"status":  "error",
		"message": "remote hangup is disabled for safety",
	})
}

// PostEvent is retained for future voice-call protocol development; its routes are disabled.
func (h *CallHandler) PostEvent(c fiber.Ctx) error {
	ctx, span := h.tracer.StartFromFiberCtx(c)
	defer span.End()

	ctxLogger := h.tracer.CtxLogger(h.logger, span)

	var request requests.CallStatusUpdate
	if err := c.Bind().Body(&request); err != nil {
		return h.responseBadRequest(c, err)
	}

	status := entities.CallStatus(request.Status)
	switch status {
	case entities.CallStatusDialing, entities.CallStatusCompleted, entities.CallStatusFailed:
	default:
		return h.responseUnprocessableEntity(c, nil, fmt.Sprintf("invalid call status [%s]", request.Status))
	}

	call, err := h.service.Get(ctx, h.userIDFomContext(c), c.Params("callID"))
	if stacktrace.GetCode(err) == repositories.ErrCodeNotFound {
		return h.responseNotFound(c, fmt.Sprintf("call with id [%s] not found", c.Params("callID")))
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot load call [%s] before status update", c.Params("callID")))
		return h.responseInternalServerError(c)
	}
	if !h.authorizePhoneAPIKey(c, call.Owner) {
		ctxLogger.Warn(stacktrace.NewErrorf("phone API key is not authorized to update call [%s] for owner [%s]", c.Params("callID"), call.Owner))
		return h.responsePhoneAPIKeyUnauthorized(c, call.Owner, h.userFromContext(c))
	}

	call, err = h.service.UpdateStatus(ctx, h.userIDFomContext(c), c.Params("callID"), status, request.ErrorCode)
	if stacktrace.GetCode(err) == repositories.ErrCodeInvalidCallTransition {
		return h.responseConflict(c, err.Error())
	}
	if err != nil {
		ctxLogger.Error(stacktrace.Propagatef(err, "cannot update call [%s] with status [%s]", c.Params("callID"), request.Status))
		return h.responseInternalServerError(c)
	}
	return h.responseOK(c, "call status updated", call)
}

// parseIntOr parses a query string int with a fallback default.
func parseIntOr(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	if n, err := strconv.Atoi(value); err == nil {
		return n
	}
	return fallback
}
