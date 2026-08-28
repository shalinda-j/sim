package services

import (
	"context"
	"fmt"
	"time"

	"firebase.google.com/go/messaging"
	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/stacktrace"
)

// SendCallRequest sends an FCM data message instructing the phone to place a voice call.
func (service *PhoneNotificationService) SendCallRequest(ctx context.Context, call *entities.Call) error {
	ctx, span, ctxLogger := service.tracer.StartWithLogger(ctx, service.logger)
	defer span.End()

	phone, err := service.phoneRepository.Load(ctx, call.UserID, call.Owner)
	if err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot load phone [%s] for user [%s]", call.Owner, call.UserID))
	}
	if phone.FcmToken == nil {
		msg := fmt.Sprintf("phone [%s] has no FCM token. Reinstall the app on the phone.", phone.PhoneNumber)
		return service.tracer.WrapErrorSpan(span, stacktrace.NewError("%s", msg))
	}

	ttl := 30 * time.Second
	result, err := service.messagingClient.Send(ctx, &messaging.Message{
		Data: map[string]string{
			"KEY_CALL_ID":      call.ID.String(),
			"KEY_CALL_ACTION":  "PLACE",
			"KEY_CALL_CONTACT": call.Contact,
			"KEY_MESSAGE_SIM":  string(call.SIM),
		},
		Android: &messaging.AndroidConfig{
			Priority: "high", // calls are time-sensitive
			TTL:      &ttl,
		},
		Token: *phone.FcmToken,
	})
	if err != nil {
		return service.tracer.WrapErrorSpan(span, stacktrace.Propagatef(err, "cannot send call request FCM for call [%s]", call.ID))
	}
	ctxLogger.Info(fmt.Sprintf("call request FCM [%s] sent for call [%s]", result, call.ID))
	return nil
}
