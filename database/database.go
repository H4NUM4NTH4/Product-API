package database

import (
	"fmt"
	"product-api/models"
	"time"
)

// Database simulates a slow database
// In real life this would be PostgreSQL, MySQL, MongoDB etc.
// We fake it with a map + artificial delay
type Database struct {
	products map[int]*models.Product
}

// NewDatabase creates a fake database with some products
func NewDatabase() *Database {
	db := &Database{
		products: make(map[int]*models.Product),
	}

	// Seed some fake products
	// Like INSERT INTO products VALUES (...)
	db.products[1] = &models.Product{
		ID:          1,
		Name:        "iPhone 15 Pro",
		Description: "Latest Apple flagship smartphone",
		Price:       134900.00,
		Stock:       500,
		Category:    "Electronics",
	}
	db.products[2] = &models.Product{
		ID:          2,
		Name:        "Samsung Galaxy S24",
		Description: "Samsung's premium Android phone",
		Price:       79999.00,
		Stock:       300,
		Category:    "Electronics",
	}
	db.products[3] = &models.Product{
		ID:          3,
		Name:        "Sony WH-1000XM5",
		Description: "Best noise cancelling headphones",
		Price:       29990.00,
		Stock:       150,
		Category:    "Audio",
	}
	db.products[4] = &models.Product{
		ID:          4,
		Name:        "MacBook Pro M3",
		Description: "Apple's most powerful laptop",
		Price:       199900.00,
		Stock:       100,
		Category:    "Computers",
	}
	db.products[5] = &models.Product{
		ID:          5,
		Name:        "Nike Air Max 270",
		Description: "Comfortable running shoes",
		Price:       12995.00,
		Stock:       1000,
		Category:    "Footwear",
	}

	return db
}

// GetProduct fetches a product by ID
// We add a 300ms artificial delay to simulate a real DB query
// Real databases take 50-500ms depending on query complexity
func (db *Database) GetProduct(id int) (*models.Product, error) {
	// Simulate database query time
	// This is why caching matters — 300ms every request is SLOW
	fmt.Printf("🗄️  Database query for product %d (slow!)\n", id)
	time.Sleep(300 * time.Millisecond) // artificial slowness

	product, ok := db.products[id]
	if !ok {
		return nil, fmt.Errorf("product %d not found", id)
	}

	return product, nil
}

// GetAllProducts returns all products
// Also slow — simulates a full table scan
func (db *Database) GetAllProducts() []*models.Product {
	fmt.Println("🗄️  Database query for ALL products (very slow!)")
	time.Sleep(500 * time.Millisecond) // even slower — more data

	products := make([]*models.Product, 0, len(db.products))
	for _, p := range db.products {
		products = append(products, p)
	}
	return products
}

// UpdateProduct updates a product's price and stock
// When we update, we MUST invalidate the cache
// Otherwise cache shows old data!
func (db *Database) UpdateProduct(id int, price float64, stock int) (*models.Product, error) {
	fmt.Printf("🗄️  Database update for product %d\n", id)
	time.Sleep(200 * time.Millisecond)

	product, ok := db.products[id]
	if !ok {
		return nil, fmt.Errorf("product %d not found", id)
	}

	product.Price = price
	product.Stock = stock
	return product, nil
}