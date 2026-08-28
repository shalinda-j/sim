package validators

import (
	"context"
	"testing"

	"github.com/NdoleStudio/httpsms/pkg/requests"
	"github.com/stretchr/testify/require"
)

func TestCallHandlerValidatorRejectsNonE164AndServiceCodes(t *testing.T) {
	validator := NewCallHandlerValidator()

	tests := []struct {
		name    string
		owner   string
		contact string
		field   string
	}{
		{name: "owner without plus", owner: "12025550123", contact: "+12025550124", field: "owner"},
		{name: "contact with formatting", owner: "+12025550123", contact: "+1 202-555-0124", field: "contact"},
		{name: "MMI owner", owner: "*#06#", contact: "+12025550124", field: "owner"},
		{name: "USSD contact", owner: "+12025550123", contact: "*123#", field: "contact"},
		{name: "service code contact", owner: "+12025550123", contact: "911", field: "contact"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			errors := validator.ValidateCreate(context.Background(), requests.CallCreate{
				Owner:   test.owner,
				Contact: test.contact,
				SIM:     "SIM1",
			})

			require.Contains(t, errors, test.field)
		})
	}
}
