package models

type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	Dob  string `json:"dob" validate:"required,valid_dob"`
}

type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	Dob  string `json:"dob" validate:"required,valid_dob"`
}

type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	Dob  string `json:"dob"`
	Age  *int   `json:"age,omitempty"`
}
