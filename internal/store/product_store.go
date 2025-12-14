package store

import (
	"crud/internal/model"
	"database/sql"
)

type ProductStore interface {
	GetProductByID(id int) (*model.Product, error)
	GetProducts() ([]*model.Product, error)
	SaveProduct(product *model.Product) (*model.Product, error)
	UpdateProduct(id int, product *model.Product) (*model.Product, error)
	DeleteProduct(id int) error
}

type store struct {
	db *sql.DB
}

func New(db *sql.DB) ProductStore {
	return &store{db: db}
}

func (s *store) GetProducts() ([]*model.Product, error) {
	q := "SELECT id, name, price FROM products"

	rows, err := s.db.Query(q)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var products []*model.Product

	for rows.Next() {
		product := &model.Product{}

		if err := rows.Scan(&product.ID, &product.Name, &product.Price); err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	return products, nil
}

func (s *store) GetProductByID(id int) (*model.Product, error) {

	q := "SELECT id, name, price FROM products WHERE id = ?"

	product := &model.Product{}

	err := s.db.QueryRow(q, id).Scan(&product.ID, &product.Name, &product.Price)

	if err != nil {
		return nil, err
	}

	return product, nil

}

func (s *store) SaveProduct(product *model.Product) (*model.Product, error) {
	q := "INSERT INTO  products (name, price) VALUES (?, ?)"

	res, err := s.db.Exec(q, product.Name, product.Price)

	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()

	if err != nil {
		return nil, err
	}

	product.ID = int(id)

	return product, nil

}

func (s *store) UpdateProduct(id int, product *model.Product) (*model.Product, error) {
	q := "UPDATE products SET name = ?, price = ? WHERE id = ?"

	_, err := s.db.Exec(q, product.Name, product.Price, id)

	if err != nil {
		return nil, err
	}

	product.ID = id

	return product, nil
}

func (s *store) DeleteProduct(id int) error {
	q := "DELETE FROM products WHERE id = ?"

	_, err := s.db.Exec(q, id)

	return err
}
