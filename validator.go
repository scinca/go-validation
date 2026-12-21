package validation

import "strings"

/* Usage Idea (pseudo code)
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type LoginValidator struct {
		validation.BaseValidator[LoginRequest]
	}

func NewValidator() *LoginValidator{
v := &validation.BaseValidator{}

		v.RuleFor(func(x CreateUserRequest) string {
			return x.Email
		}).NotEmpty().LengthBetween(10, 20)

		v.RuleFor("Password")
	}
	return v
*/

type Rule[P any] func(P) *ValidationError

func NotEmpty() Rule[string] {
	return func(s string) *ValidationError {
		if strings.TrimSpace(s) == "" {
			return &ValidationError{} // TODO:sKEY
		}
		return nil
	}
}

type RuleSet[T any] interface {
	validate(T) *ValidationError
}

type BaseValidator[T any] struct {
	sets map[string]RuleSet[T]
}

func (v *BaseValidator[T]) Validate(input T) []ValidationError {
	var out []ValidationError
	for key, ruleSet := range v.sets {
		if err := ruleSet.validate(input); err != nil {
			err.PropertyName = key
			out = append(out, *err)
		}
	}
	return out
}

func (v *BaseValidator[T]) RuleFor[P any](key string, selector func(T) P) *RuleBuilder[T, P] {
	return &RuleBuilder[T, P]{key: key, selector: selector}
}
