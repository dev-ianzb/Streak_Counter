// repository.go
package main

import (
	"database/sql"
	"fmt"
)

type ProductRepo struct {
	db *sql.DB
}

func NewProductRepo(db *sql.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

// CREATE
func (r *ProductRepo) Create(p Product) (int, error) {
	query := `INSERT INTO products (name, price, quantity) VALUES ($1, $2, $3) RETURNING id`
	var id int
	err := r.db.QueryRow(query, p.Name, p.Price, p.Quantity).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create product: %w", err)
	}
	return id, nil
}

// READ (single)
func (r *ProductRepo) GetByID(id int) (Product, error) {
	query := `SELECT id, name, price, quantity FROM products WHERE id = $1`
	var p Product
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.Price, &p.Quantity)
	if err != nil {
		if err == sql.ErrNoRows {
			return Product{}, fmt.Errorf("product %d not found", id)
		}
		return Product{}, err
	}
	return p, nil
}

// READ (list)
func (r *ProductRepo) GetAll() ([]Product, error) {
	query := `SELECT id, name, price, quantity FROM products ORDER BY id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // ALWAYS close rows, or you leak connections

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Quantity); err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	// rows.Next() swallows errors — check after the loop
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

// UPDATE
func (r *ProductRepo) Update(p Product) error {
	query := `UPDATE products SET name=$1, price=$2, quantity=$3 WHERE id=$4`
	result, err := r.db.Exec(query, p.Name, p.Price, p.Quantity, p.ID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("product %d not found", p.ID)
	}
	return nil
}

// DELETE
func (r *ProductRepo) Delete(id int) error {
	query := `DELETE FROM products WHERE id=$1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("product %d not found", id)
	}
	return nil
}
