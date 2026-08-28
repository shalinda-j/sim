package validators

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/NdoleStudio/httpsms/pkg/entities"
	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/nyaruka/phonenumbers"
)

var strictE164Pattern = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)

// CallHandlerValidator validates models used by handlers.CallHandler.
type CallHandlerValidator struct {
	validator
}

// NewCallHandlerValidator creates a call handler validator.
func NewCallHandlerValidator() *CallHandlerValidator {
	return &CallHandlerValidator{}
}

// ValidateCreate validates a call placement request without normalizing unsafe dial strings.
func (validator *CallHandlerValidator) ValidateCreate(_ context.Context, request requests.CallCreate) url.Values {
	errors := url.Values{}
	validateStrictE164(errors, "owner", request.Owner)
	validateStrictE164(errors, "contact", request.Contact)

	if request.SIM != string(entities.SIM1) && request.SIM != string(entities.SIM2) {
		errors.Add("sim", fmt.Sprintf("The sim field must be one of [%s, %s]", entities.SIM1, entities.SIM2))
	}

	return errors
}

func validateStrictE164(errors url.Values, field string, value string) {
	if !strictE164Pattern.MatchString(value) {
		errors.Add(field, fmt.Sprintf("The %s field must be a valid E.164 phone number in international format", field))
		return
	}

	number, err := phonenumbers.Parse(value, phonenumbers.UNKNOWN_REGION)
	if err != nil || !phonenumbers.IsValidNumber(number) || phonenumbers.Format(number, phonenumbers.E164) != value {
		errors.Add(field, fmt.Sprintf("The %s field must be a valid E.164 phone number in international format", field))
	}
}
