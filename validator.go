package validation

/* Usage Idea (pseudo code)
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type LoginValidator struct {
		validation.BaseValidator[LoginRequest]
	}

func NewValidator() *LoginValidator{
v := &validation.BaseValidator{}

		v.RuleFor(func(x CreateUserRequest) string {
			return x.Email
		}).NotEmpty().LengthBetween(10, 20)

		v.RuleFor("Password")
	}
	return v
*/
