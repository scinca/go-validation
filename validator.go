package validation

import "slices"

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

type Validator[T any] struct {
	propertyRules []propertyRule[T]
}

func (b *Validator[T]) Validate(input T) ValidationResult {
	result := ValidationResult{}

	for _, property := range b.propertyRules {
		if err := property.validate(input); err != nil {
			result.errors = slices.Concat(result.errors, err)
		}
	}
	return result
}

type Selector[T any, P any] func(T) P

type propertyRuleBuilder[T any, P any] struct {
	key      string
	selector Selector[T, P]
	rules    []Rule[P]
}

func (rb *propertyRuleBuilder[T, P]) Validate(instance T) []ValidationError {
	var errors []ValidationError

	value := rb.selector(instance)

	for _, rule := range rb.rules {
		if err := rule.check(value); err != nil {
			errors = append(errors, *err)
		}
	}

	return errors
}

type Rule[P any] struct {
	check   func(P) *ValidationError
	message string
}

type RuleBuilder[T any, P any] struct {
	rule *propertyRuleImpl[T, P]
}

func RuleForAny[T any, P any](v *Validator[T], name string, selector Selector[T, P]) *RuleBuilder[T, P] {
	rule := &propertyRuleImpl[T, P]{
		key:      name,
		selector: selector,
	}

	v.propertyRules = append(v.propertyRules, rule)

	return &RuleBuilder[T, P]{
		rule: rule,
	}
}

func (b *RuleBuilder[T, P]) Must(predicate func(P) bool) {
	b.rule.rules = append(b.rule.rules, valueRule[P]{})
}
