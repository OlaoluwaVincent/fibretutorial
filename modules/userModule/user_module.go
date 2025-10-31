package userModule

import "github.com/olaoluwavincent/fibre-tutorial/internal/repository"

type Module struct {
	Handler *UserHandler
}

func NewModule() *Module {
	repo := repository.NewUserRepository()
	svc := NewUserService(repo)
	h := NewUserHandler(svc)
	return &Module{Handler: h}
}
