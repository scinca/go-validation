package validation

import "testing"

type sliceTestPayload struct {
	Tags []string
}

func TestRuleForSliceMinLength(t *testing.T) {
	var validator Validator[sliceTestPayload]

	validator.RuleForSlice("Tags", func(payload sliceTestPayload) []string {
		return payload.Tags
	}).MinLength(2).MaxLength(5)

	if result := validator.Validate(sliceTestPayload{Tags: []string{"go", "validation"}}); !result.IsValid() {
		t.Fatalf("expected payload with two tags to be valid, got errors: %+v", result.Errors)
	}

	result := validator.Validate(sliceTestPayload{Tags: []string{"go"}})
	if result.IsValid() {
		t.Fatal("expected payload with one tag to be invalid")
	}
	if len(result.Errors) != 1 {
		t.Fatalf("expected one validation error, got %d: %+v", len(result.Errors), result.Errors)
	}
	if result.Errors[0].Property != "Tags" {
		t.Errorf("expected error property to be Tags, got %q", result.Errors[0].Property)
	}
}
