// Package httpinput connects shared input validation to Huma requests.
package httpinput

import (
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/SaricLuka/stelis/internal/validations"
	"github.com/danielgtaylor/huma/v2"
)

// Input validates a struct body using its validate tags before the handler runs.
// Use *Input[YourBody] as a Huma handler's input parameter.
type Input[T any] struct {
	Body T
}

func (input *Input[T]) Resolve(_ huma.Context) []error {
	issues, err := validations.Struct(input.Body)
	if err != nil {
		serror.Log(err)
		return []error{huma.Error500InternalServerError("Unable to validate request body.")}
	}
	var details []error
	for _, issue := range issues {
		details = append(details, &huma.ErrorDetail{
			Location: "body." + issue.Field,
			Message:  issue.Message,
		})
	}
	return details
}
