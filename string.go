package validation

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
