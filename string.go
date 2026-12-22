package validation

import (
	"fmt"
	"strings"
)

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

func (b *StringRuleBuilder[T, P]) MinLength(target int) *StringRuleBuilder[T, P] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check: func(value P) bool {
			return len(value) >= target
		},
		message: fmt.Sprintf("%s must contain at least %d characters", b.rule.key, target),
	})
	return b
}

func (b *StringRuleBuilder[T, P]) MaxLength(target int) *StringRuleBuilder[T, P] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check: func(value P) bool {
			return len(value) <= target
		},
		message: fmt.Sprintf("%s must contain a maximum of %d characters", b.rule.key, target),
	})
	return b
}

// LengthBetween checks if the length is between lower and upper (inclusive).
func (b *StringRuleBuilder[T, P]) LengthBetween(lower, upper int) *StringRuleBuilder[T, P] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check: func(value P) bool {
			length := len(value)
			return length >= lower && length <= upper
		},
		message: fmt.Sprintf("%s must be between %d and %d characters long", b.rule.key, lower, upper),
	})
	return b
}

func (b *StringRuleBuilder[T, P]) StartsWith(target string) *StringRuleBuilder[T, P] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check: func(value P) bool {
			return strings.HasPrefix(string(value), target)
		},
		message: fmt.Sprintf("%s must start with %s", b.rule.key, target),
	})
	return b
}

func (b *StringRuleBuilder[T, P]) StartsWithCaseInsensitive(target string) *StringRuleBuilder[T, P] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check: func(value P) bool {
			return strings.HasPrefix(strings.ToLower(string(value)), strings.ToLower(target))
		},
	})
	return b
}

func (b *StringRuleBuilder[T, P]) EqualTo(target string) *StringRuleBuilder[T, P] {
	b.rule.rules = append(b.rule.rules, valueRule[P]{
		check: func(value P) bool {
			return string(value) == target
		},
		message: fmt.Sprintf("%s must be equal to %s", b.rule.key, target),
	})
	return b
}
