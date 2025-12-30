package users

type Repository interface {
	GetAllUsers() map[int]User
	AddUser(user User) int
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAllUsers() []User {
	userMap := s.repo.GetAllUsers()
	users := make([]User, 0, len(userMap))
	for _, user := range userMap {
		users = append(users, user)
	}
	return users
}

func (s *Service) CreateUser(name string) int {
	user := User{
		ID:   len(s.GetAllUsers()) + 1,
		Name: name,
	}
	return s.repo.AddUser(user)
}
