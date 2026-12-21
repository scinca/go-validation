package validation

type RuleBuilder[T any, P any] struct {
	key      string
	rules    []Rule[P]
	selector func(T) P
}

func (c *RuleBuilder[T, P]) validate(model T) []ValidationError {
	val := c.selector(model)

	var errors []ValidationError
	for _, rule := range c.rules {
		if err := rule(val); err != nil {
			err.PropertyName = c.key
			errors = append(errors, *err) // TODO:
		}
	}
	return errors
}

func (rb *RuleBuilder[T, P]) Length(target int)
