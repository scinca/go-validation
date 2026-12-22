package validation

import (
	"slices"
)

// Validator is the validator that collects rules for each property.
// It does not have any internal state (beyond the rules), which makes it safe for concurrent use. (TODO: testing)
type Validator[T any] struct {
	propertyRules []propertyRule[T]
}

func (v *Validator[T]) Validate(input T) ValidationResult {
	result := ValidationResult{}

	for _, rule := range v.propertyRules {
		result.Errors = slices.Concat(result.Errors, rule.validate(input))
	}
	return result
}

// Selector is used to get the value of a Property P.
type Selector[T any, P any] func(T) P

// RuleFor is the base which creates a RuleBuilder that collects and chains all individual rules.
// This is the most basic `any`version. If you need special properties or checks then a more special builder is required (eg. Slice)
// Since go currently does not offer a way to have methods with generic constraints on it's receivers eg: RuleFor[P ~[]E, E any]
func RuleFor[T any, P any](v *Validator[T], name string, selector Selector[T, P]) *RuleBuilder[T, P] {
	rule := &propertyRuleImpl[T, P]{
		key:      name,
		selector: selector,
	}
	v.propertyRules = append(v.propertyRules, rule)

	return &RuleBuilder[T, P]{rule: rule}
}

type RuleBuilder[T any, P any] struct {
	rule *propertyRuleImpl[T, P]
}

func (b *RuleBuilder[T, P]) Must(predicate func(P) bool) *RuleBuilder[T, P] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check:   predicate,
		message: "Predicate Failed",
	})

	return b
}
