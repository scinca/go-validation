package validation

type ValidationError struct {
	Detail  string `json:"detail"`
	Pointer string `json:"pointer"`
}

type ProblemDetails struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Status   int               `json:"status"`
	Detail   string            `json:"detail"`
	Instance string            `json:"instance"`
	Errors   []ValidationError `json:"errors"`
}
