package validation

type ValidationError struct {
	PropertyName string
	Errors       []string
}

func (ve *ValidationError) AddError(error string) {
	ve.Errors = append(ve.Errors)
}
