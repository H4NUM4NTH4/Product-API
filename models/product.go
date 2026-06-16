package models

// Product represents a product in our store
// Like a Java DTO class — just holds data
// In Java:
// public class Product {
//     private int id;
//     private String name;
//     ...
// }
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	Category    string  `json:"category"`
}