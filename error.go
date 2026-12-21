package validation

type ValidationResult struct {
	Errors []ValidationError
}

type ValidationError struct {
	Message  string `json:"detail"`
	Property string `json:"pointer"`
}

func (vr *ValidationResult) IsValid() bool {
	return len(vr.Errors) == 0
}

type ProblemDetails struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Status   int               `json:"status"`
	Detail   string            `json:"detail"`
	Instance string            `json:"instance"`
	Errors   []ValidationError `json:"errors"`
}
