package dto

type UserLogin struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type UserSignUp struct {
	UserLogin
	Phone string `json:"phone" validate:"required,e164"`
}
