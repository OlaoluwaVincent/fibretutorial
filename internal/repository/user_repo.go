package repository

import "github.com/olaoluwavincent/fibre-tutorial/internal/model"

type UserRepository interface {
	FindByID(id int) (*model.User, error)
}

type userRepo struct{}

func NewUserRepository() UserRepository {
	return &userRepo{}
}

func (r *userRepo) FindByID(id int) (*model.User, error) {
	// Simulate DB query
	if id == 1 {
		return &model.User{ID: 1, Name: "Alice"}, nil
	}
	return nil, nil // not found
}
