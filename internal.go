package validation

type valueRule[P any] struct {
	check   func(P) bool
	message string
}

type propertyRule[T any] interface {
	validate(T) []ValidationError
}

type propertyRuleImpl[T any, P any] struct {
	key      string
	selector Selector[T, P]
	rules    []valueRule[P]
}

func (pr *propertyRuleImpl[T, P]) validate(instance T) []ValidationError {
	var errors []ValidationError

	value := pr.selector(instance)

	for _, r := range pr.rules {
		if err := r.check(value); err != nil {
			errors = append(errors, *err)
		}
	}

	return errors
}
