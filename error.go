package validation

type ValidationError struct {
	PropertyName string
	Errors       []string
}

type ProblemDetails struct {
	Type     string `json:"type"`
	Title    string
	Status   int
	Detail   string
	Instance string
	Errors   []ValidationError // TODO Properly serialize to "PropertyName": [errors]
}
