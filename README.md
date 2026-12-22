# go-validation
A FluentValidation inspired library for Go. It aims to be a type safe and more ergonomic approach over eg. go-playground


## Usage Example
```go
type LoginRequest struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

type LoginValidator struct{
	validation.Validator[LoginRequest]
}
```
