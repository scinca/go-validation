package validation

import "fmt"

type SliceRuleBuilder[T any, P ~[]E, E any] struct {
	*RuleBuilder[T, P]
}

func RuleForSlice[T any, P ~[]E, E any](v *Validator[T], name string, selector Selector[T, P]) *SliceRuleBuilder[T, P, E] {
	return &SliceRuleBuilder[T, P, E]{
		RuleBuilder: RuleFor(v, name, selector),
	}
}

func (b *SliceRuleBuilder[T, P, E]) Must(predicate func(P) bool) *SliceRuleBuilder[T, P, E] {
	b.RuleBuilder.Must(predicate)
	return b
}

func (b *SliceRuleBuilder[T, P, E]) MinLength(min int) *SliceRuleBuilder[T, P, E] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check: func(value P) bool {
			return len(value) >= min
		},
		message: fmt.Sprintf("Must contain at least %d elements", min),
	})

	return b
}

func (b *SliceRuleBuilder[T, P, E]) MaxLength(max int) *SliceRuleBuilder[T, P, E] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check: func(value P) bool {
			return len(value) <= max
		},
		message: fmt.Sprintf("Must contain at maximum %d elements", max),
	})
	return b
}
