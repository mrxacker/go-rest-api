package users

type CreateUserDTO struct {
	Name string `json:"name" binding:"required"`
}

type CreateUserResponseDTO struct {
	ID int `json:"id"`
}

type UpdateUserDTO struct {
	Name string `json:"name" binding:"required"`
}

type UserResponseDTO struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type UsersListResponseDTO struct {
	Users []UserResponseDTO `json:"users"`
}
