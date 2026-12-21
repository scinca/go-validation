package govalidations

type Validator[T any] struct {
}

func (v Validator[T]) Validate(input T) error {
	return nil
}
