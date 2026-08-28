package entities

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCallStatusCanTransitionTo(t *testing.T) {
	tests := []struct {
		name string
		from CallStatus
		to   CallStatus
		want bool
	}{
		{name: "queued to dialing", from: CallStatusQueued, to: CallStatusDialing, want: true},
		{name: "queued to failed", from: CallStatusQueued, to: CallStatusFailed, want: true},
		{name: "dialing to completed", from: CallStatusDialing, to: CallStatusCompleted, want: true},
		{name: "dialing to failed", from: CallStatusDialing, to: CallStatusFailed, want: true},
		{name: "queued cannot be reported by phone", from: CallStatusDialing, to: CallStatusQueued, want: false},
		{name: "ringing is not part of coarse lifecycle", from: CallStatusDialing, to: CallStatus("ringing"), want: false},
		{name: "answered is not part of coarse lifecycle", from: CallStatusDialing, to: CallStatus("answered"), want: false},
		{name: "hangup requested is not part of coarse lifecycle", from: CallStatusDialing, to: CallStatus("hangup-requested"), want: false},
		{name: "completed cannot reverse", from: CallStatusCompleted, to: CallStatusDialing, want: false},
		{name: "failed cannot reverse", from: CallStatusFailed, to: CallStatusDialing, want: false},
		{name: "same supported status is idempotent", from: CallStatusDialing, to: CallStatusDialing, want: true},
		{name: "same unsupported status is rejected", from: CallStatus("answered"), to: CallStatus("answered"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.from.CanTransitionTo(tt.to))
		})
	}
}

func TestCall_DoesNotExposeTalkDuration(t *testing.T) {
	_, exists := reflect.TypeOf(Call{}).FieldByName("DurationSec")
	require.False(t, exists, "Call must not expose talk duration when answered tracking is unavailable")
}
