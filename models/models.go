package models

import (
	"database/sql"
	"fmt"
)

type Product struct {
	ID             int     `json:"id"`
	ProductName    string  `json:"product_name"`
	Category       string  `json:"category"`
	Manufacturer   string  `json:"manufacturer"`
	WarrantyMonths int     `json:"warranty_months"`
	Price          float64 `json:"price"`
}

type SearchParams struct {
	ProductName  string  `json:"product_name"`
	Manufacturer string  `json:"manufacturer"`
	MinPrice     float64 `json:"min_price"`
	MaxPrice     float64 `json:"max_price"`
}

func GetAllProducts(db *sql.DB) ([]Product, error) {
	query := `
		SELECT p.id, pn.name, pn.category, m.name, p.warranty_months, p.price
		FROM products p
		JOIN product_names pn ON p.product_name_id = pn.id
		JOIN manufacturers m ON p.manufacturer_id = m.id
		ORDER BY p.id
	`
	return executeQuery(db, query)
}

func SearchProducts(db *sql.DB, params SearchParams) ([]Product, error) {
	query := `
		SELECT p.id, pn.name, pn.category, m.name, p.warranty_months, p.price
		FROM products p
		JOIN product_names pn ON p.product_name_id = pn.id
		JOIN manufacturers m ON p.manufacturer_id = m.id
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 1

	if params.ProductName != "" {
		query += fmt.Sprintf(" AND pn.name ILIKE $%d", argCount)
		args = append(args, "%"+params.ProductName+"%")
		argCount++
	}

	if params.Manufacturer != "" {
		query += fmt.Sprintf(" AND m.name ILIKE $%d", argCount)
		args = append(args, "%"+params.Manufacturer+"%")
		argCount++
	}

	if params.MinPrice > 0 {
		query += fmt.Sprintf(" AND p.price >= $%d", argCount)
		args = append(args, params.MinPrice)
		argCount++
	}

	if params.MaxPrice > 0 {
		query += fmt.Sprintf(" AND p.price <= $%d", argCount)
		args = append(args, params.MaxPrice)
		argCount++
	}

	query += " ORDER BY p.price"

	return executeQuery(db, query, args...)
}

func executeQuery(db *sql.DB, query string, args ...interface{}) ([]Product, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.ID, &p.ProductName, &p.Category, &p.Manufacturer, &p.WarrantyMonths, &p.Price)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil
}

func GetManufacturers(db *sql.DB) ([]string, error) {
	query := "SELECT name FROM manufacturers ORDER BY name"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var manufacturers []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		manufacturers = append(manufacturers, name)
	}
	return manufacturers, nil
}

func GetProductNames(db *sql.DB) ([]string, error) {
	query := "SELECT name FROM product_names ORDER BY name"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, nil
}