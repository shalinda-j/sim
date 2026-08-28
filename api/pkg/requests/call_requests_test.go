package requests

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCallStatusUpdate_RejectsDurationSeconds(t *testing.T) {
	var request CallStatusUpdate
	err := json.Unmarshal([]byte(`{"status":"completed","duration_seconds":42,"timestamp":"2026-08-27T08:00:00Z"}`), &request)

	require.EqualError(t, err, "duration_seconds is disabled because answered and talk-duration tracking are unavailable")
}
