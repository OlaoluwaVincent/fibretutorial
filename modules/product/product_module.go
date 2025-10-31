package productModule

import "github.com/olaoluwavincent/fibre-tutorial/internal/repository"

type Module struct {
	Handler *ProductHandler
}

func NewModule() *Module {
	repo := repository.NewProductRepository()
	svc := NewProductService(repo)
	h := NewProductHandler(svc)
	return &Module{Handler: h}
}
