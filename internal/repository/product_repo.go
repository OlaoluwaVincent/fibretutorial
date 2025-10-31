package repository

import "github.com/olaoluwavincent/fibre-tutorial/internal/model"

type ProductRepository interface {
	FindAll() ([]*model.Product, error)
}

type productRepo struct{}

func NewProductRepository() ProductRepository {
	return &productRepo{}
}

func (r *productRepo) FindAll() ([]*model.Product, error) {
	return []*model.Product{
		{ID: 1, Name: "Laptop", Price: 999.99},
		{ID: 2, Name: "Mouse", Price: 29.99},
	}, nil
}
