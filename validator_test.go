package validation

import "testing"

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginValidator struct {
	Validator[LoginRequest]
}

func TestValidationSetui(t *testing.T) {

}
