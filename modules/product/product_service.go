package productModule

import (
	"github.com/olaoluwavincent/fibre-tutorial/internal/model"
	"github.com/olaoluwavincent/fibre-tutorial/internal/repository"
)

type ProductService interface {
	ListProducts() ([]*model.Product, error)
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) ListProducts() ([]*model.Product, error) {
	return s.repo.FindAll()
}
