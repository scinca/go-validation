package validation

// valueRule is a single validation rule on a property.
// Usage:
//
//	func (b *SliceRuleBuilder[T, P, E]) MinLength(min int) *SliceRuleBuilder[T, P, E] {
//			b.rule.rules = append(b.rule.rules, valueRule[P]{
//				check: func(value P) bool {
//				return len(value) >= min
//				},
//				message: fmt.Sprintf("Must contain at least %d elements", min),
//			})
//			return b
//		}
type valueRule[P any] struct {
	check   func(P) bool
	message string
}

// propertyRule is a interface that is non generic about the type of the property which is validated.
// It's only implementation is in propertyRuleImpl.
type propertyRule[T any] interface {
	validate(T) []ValidationError
}

var _ propertyRule[struct{}] = (*propertyRuleImpl[struct{}, string])(nil)

// propertyRuleImpl is the internal structure that collects the rules for a value.
type propertyRuleImpl[T any, P any] struct {
	key      string
	selector Selector[T, P]
	rules    []valueRule[P]
}

// validate checks all rules applied to one property and returns an array of ValidationError.
func (pr *propertyRuleImpl[T, P]) validate(instance T) []ValidationError {
	var errors []ValidationError
	value := pr.selector(instance)
	for _, r := range pr.rules {
		if !r.check(value) {
			errors = append(errors, ValidationError{
				Message:  r.message,
				Property: pr.key,
			})
		}
	}
	return errors
}
