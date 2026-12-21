package validation

import (
	"slices"
)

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

type Selector[T any, P any] func(T) P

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
