package dtos

type CreateUserDto struct {
	Fullname string `json:"fullname" biding:"required"`
	Username string `json:"username" biding:"required"`
	Email    string `json:"email" biding:"required,email"`
	Password  string `json:"password" biding:"required, min=8,max=128"`
}


type UpdateUserDto struct {
	Fullname string `json:"fullname" biding:"required"`
	Username string `json:"username" biding:"required"`
	Email    string `json:"email" biding:"required,email"`
	Password  string `json:"password" biding:"required, min=8,max=128"`
}