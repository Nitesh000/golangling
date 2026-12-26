// validators: validator: rules as tags (one possible solution)

package validators

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

type SignUp struct {
	Name  string   `validate:"required,min=3,max=20"`
	Email string   `validate:"required,email"`
	Age   int      `validate:"gte=18,lte=130"`
	Plan  string   `validate:"oneof=free pro"`
	Site  string   `validate:"omitempty,url"`
	Tags  []string `validate:"max=3,dive,required"`
}

var validate = validator.New(validator.WithRequiredStructEnabled())

// Check returns the broken rule per field, for example {"Age": "gte"}. The map
// is empty when everything is fine.
func Check(s SignUp) map[string]string {
	problems := map[string]string{}
	var verrs validator.ValidationErrors
	if errors.As(validate.Struct(s), &verrs) {
		for _, e := range verrs {
			problems[e.Field()] = e.Tag()
		}
	}
	return problems
}
