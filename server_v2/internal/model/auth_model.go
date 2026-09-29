package model

type RegisterUserRequest struct {
	Username string `validate:"required,min=2" json:"username"`
	Password string `validate:"required,min=8" json:"password"`
}

type LoginRequest struct {
	Username string `validate:"required,min=2" json:"username"`
	Password string `validate:"required,min=8" json:"password"`
}
