package entities

import (
	"time"

	"github.com/google/uuid"
)

// CallStatus is the lifecycle status of a gateway call
type CallStatus string

const (
	// CallStatusQueued means the call request is stored and waiting for FCM dispatch.
	// It is internal API state and cannot be reported by a gateway phone.
	CallStatusQueued = "queued"

	// CallStatusDialing means the phone has received the request and is placing the call.
	CallStatusDialing = "dialing"

	// CallStatusCompleted means the phone returned to idle after dialing.
	// It does not imply that the remote party answered.
	CallStatusCompleted = "completed"

	// CallStatusFailed means the call could not be placed.
	CallStatusFailed = "failed"
)

// CallDirection of the call placed through the gateway
type CallDirection string

const (
	// CallDirectionOutgoing is a call placed from the owner phone via the API
	CallDirectionOutgoing CallDirection = "outgoing"
)

// CanTransitionTo reports whether a call lifecycle update is forward-only.
// Repeating the current status is accepted so retried phone events are idempotent.
func (status CallStatus) CanTransitionTo(next CallStatus) bool {
	switch status {
	case CallStatusQueued, CallStatusDialing, CallStatusCompleted, CallStatusFailed:
	default:
		return false
	}

	if status == next {
		return true
	}

	switch status {
	case CallStatusQueued:
		return next == CallStatusDialing || next == CallStatusFailed
	case CallStatusDialing:
		return next == CallStatusCompleted || next == CallStatusFailed
	default:
		return false
	}
}

// Call represents a voice call placed through the gateway phone
type Call struct {
	ID        uuid.UUID     `json:"id" gorm:"primaryKey;type:uuid;" bson:"_id" example:"32343a19-da5e-4b1b-a767-3298a73703cb"`
	UserID    UserID        `json:"user_id" bson:"user_id" example:"WB7DRDWrJZRGbYrv2CKGkqbzvqdC"`
	Owner     string        `json:"owner" gorm:"index:idx_calls_owner_created_at" bson:"owner" example:"+180****0199"`
	Contact   string        `json:"contact" bson:"contact" example:"+180****0100"`
	Status    CallStatus    `json:"status" bson:"status" example:"queued"`
	Direction CallDirection `json:"direction" bson:"direction" example:"outgoing"`
	SIM       SIM           `json:"sim" bson:"sim" example:"SIM1"`
	ErrorCode *string       `json:"error_code,omitempty" bson:"error_code,omitempty"`
	CreatedAt time.Time     `json:"created_at" bson:"created_at" example:"2022-06-05T14:26:01.520828+03:00"`
	UpdatedAt time.Time     `json:"updated_at" bson:"updated_at" example:"2022-06-05T14:26:01.520828+03:00"`
}
