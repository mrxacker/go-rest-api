package inmemory

import (
	"github.com/mrxacker/rest-api/internal/domain/users"
)

type UserRepo struct {
	users map[int]users.User
}

func NewUserRepo() *UserRepo {
	return &UserRepo{
		users: make(map[int]users.User),
	}
}

func (r *UserRepo) GetAllUsers() map[int]users.User {
	return r.users
}

func (r *UserRepo) AddUser(user users.User) int {
	r.users[user.ID] = user
	return user.ID
}
