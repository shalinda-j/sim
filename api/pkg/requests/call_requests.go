package requests

import (
	"encoding/json"
	"errors"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/services"
	"github.com/nyaruka/phonenumbers"
)

// CallCreate is the payload for placing a new voice call
type CallCreate struct {
	request
	Owner   string `json:"owner" example:"+180****0199"`
	Contact string `json:"contact" example:"+180****0100"`
	SIM     string `json:"sim" example:"SIM1"`
}

// Sanitize normalizes phone numbers and SIM.
func (input *CallCreate) Sanitize() *CallCreate {
	input.Owner = input.sanitizeAddress(input.Owner)
	input.Contact = input.sanitizeContact(input.Owner, input.Contact)
	input.SIM = input.sanitizeSIM(input.SIM)
	return input
}

// ToPlaceCallParams converts CallCreate to services.PlaceCallParams.
func (input *CallCreate) ToPlaceCallParams(userID entities.UserID) *services.PlaceCallParams {
	owner, _ := phonenumbers.Parse(input.Owner, phonenumbers.UNKNOWN_REGION)
	return &services.PlaceCallParams{
		UserID:  userID,
		Owner:   phonenumbers.Format(owner, phonenumbers.E164),
		Contact: input.Contact,
		SIM:     entities.SIM(input.SIM),
	}
}

// CallStatusUpdate is the payload the gateway phone sends to report coarse call state changes.
type CallStatusUpdate struct {
	request
	Status    string  `json:"status" example:"dialing"`
	ErrorCode *string `json:"error_code,omitempty" example:"CALL_REJECTED"`
	Timestamp string  `json:"timestamp" example:"2024-01-15T10:30:00Z"`
}

// UnmarshalJSON rejects talk-duration claims because the gateway cannot determine
// whether the remote party answered.
func (input *CallStatusUpdate) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if _, exists := fields["duration_seconds"]; exists {
		return errors.New("duration_seconds is disabled because answered and talk-duration tracking are unavailable")
	}

	type callStatusUpdate CallStatusUpdate
	var decoded callStatusUpdate
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*input = CallStatusUpdate(decoded)
	return nil
}
