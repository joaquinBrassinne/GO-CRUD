package service

import (
	"crud/internal/model"
	"crud/internal/store"
	"errors"
)

type ProductService struct {
	// Implementation will go here
	store store.ProductStore
}

func New(store store.ProductStore) *ProductService {
	return &ProductService{
		store: store,
	}
}

func (p *ProductService) GetProducts() ([]*model.Product, error) {

	products, err := p.store.GetProducts()

	if err != nil {
		return nil, err
	}

	return products, nil
}

func (p *ProductService) GetProductByID(id int) (*model.Product, error) {
	return p.store.GetProductByID(id)
}

func (p *ProductService) SaveProduct(product *model.Product) (*model.Product, error) {

	if product.Name == "" {
		return nil, errors.New("el producto necesita un nombre")
	}

	return p.store.SaveProduct(product)
}

func (p *ProductService) UpdateProduct(id int, product *model.Product) (*model.Product, error) {

	if product.Name == "" {
		return nil, errors.New("el producto necesita un nombre")
	}

	return p.store.UpdateProduct(id, product)
}

func (p *ProductService) DeleteProduct(id int) error {

	if id <= 0 {
		return errors.New("ID invalido")
	}

	return p.store.DeleteProduct(id)
}
