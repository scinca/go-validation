package validation

import "fmt"

type StringRuleBuilder[T any, P ~string] struct {
	*RuleBuilder[T, P]
}

func (v *Validator[T]) RuleForString[P ~string](name string, selector Selector[T, P]) *StringRuleBuilder[T, P] {
	return &StringRuleBuilder[T, P]{
		RuleBuilder: v.RuleFor(name, selector),
	}
}

func (b *StringRuleBuilder[T, P]) Must(predicate func(P) bool) *StringRuleBuilder[T, P] {
	b.RuleBuilder.Must(predicate)
	return b
}

func (b *StringRuleBuilder[T, P]) NotEmpty() *StringRuleBuilder[T, P] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check: func(value P) bool {
			return len(value) != 0
		},
		message: fmt.Sprintf("%s must not be empty", b.rule.key),
	})
	return b
}
