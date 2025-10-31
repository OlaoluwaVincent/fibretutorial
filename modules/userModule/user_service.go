package userModule

import (
	"github.com/olaoluwavincent/fibre-tutorial/internal/model"
	"github.com/olaoluwavincent/fibre-tutorial/internal/repository"
)

type UserService interface {
	GetUser(id int) (*model.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetUser(id int) (*model.User, error) {
	return s.repo.FindByID(id)
}
