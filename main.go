package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"product-api/cache"
	"product-api/database"
	"product-api/redis"
	"strconv"
	"strings"
	"time"
)

// App holds all dependencies
// Like a Spring ApplicationContext — holds all your beans
type App struct {
	db    *database.Database
	cache *cache.Cache
}

func main() {
	// Connect to YOUR Redis clone
	redisClient, err := redis.NewClient("localhost:7379")
	if err != nil {
		log.Fatal("Cannot connect to Redis clone:", err)
	}
	defer redisClient.Close()
	fmt.Println("✅ Connected to Redis clone on port 7379")

	// Create app with database and cache
	// Cache TTL = 30 seconds
	// After 30s, cached data expires and fresh DB data is fetched
	app := &App{
		db:    database.NewDatabase(),
		cache: cache.NewCache(redisClient, 30),
	}

	fmt.Println("🗄️  Fake database initialized with 5 products")
	fmt.Println("⚡ Cache initialized with 30 second TTL")

	// Register routes
	// GET  /products         → list all products
	// GET  /products/1       → get product by ID
	// PUT  /products/1       → update product (triggers cache invalidation)
	http.HandleFunc("/products", app.handleProducts)
	http.HandleFunc("/products/", app.handleProduct)

	fmt.Println("\n🌐 Product API running on port 8080")
	fmt.Println("👉 Try: http://localhost:8080/products")
	fmt.Println("👉 Try: http://localhost:8080/products/1")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

// handleProducts handles GET /products
// Returns all products — with caching
func (app *App) handleProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	start := time.Now() // track response time

	// Step 1: Try cache first
	products, err := app.cache.GetAllProducts()
	if err != nil {
		fmt.Println("Cache error:", err)
	}

	// Step 2: Cache miss — query database
	if products == nil {
		fmt.Println("❌ Cache MISS for all products — querying database...")
		products = app.db.GetAllProducts()

		// Step 3: Store in cache for next time
		if err := app.cache.SetAllProducts(products); err != nil {
			fmt.Println("Failed to cache products:", err)
		}
	}

	// Step 4: Return response
	elapsed := time.Since(start)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Response-Time", elapsed.String())
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"products":      products,
		"count":         len(products),
		"response_time": elapsed.String(),
	})

	fmt.Printf("⏱️  Response time: %s\n\n", elapsed)
}

// handleProduct handles GET /products/1 and PUT /products/1
func (app *App) handleProduct(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL
	// "/products/1" → "1" → 1
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		app.getProduct(w, r, id)
	case http.MethodPut:
		app.updateProduct(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// getProduct handles GET /products/:id
func (app *App) getProduct(w http.ResponseWriter, r *http.Request, id int) {
	start := time.Now()

	// Step 1: Check cache first
	product, err := app.cache.GetProduct(id)
	if err != nil {
		fmt.Println("Cache error:", err)
	}

	cacheStatus := "HIT"

	// Step 2: Cache miss — go to database
	if product == nil {
		cacheStatus = "MISS"
		fmt.Printf("❌ Cache MISS for product:%d — querying database...\n", id)

		product, err = app.db.GetProduct(id)
		if err != nil {
			http.Error(w, fmt.Sprintf("Product %d not found", id), http.StatusNotFound)
			return
		}

		// Step 3: Store in cache
		if err := app.cache.SetProduct(product); err != nil {
			fmt.Println("Failed to cache product:", err)
		}
	}

	// Step 4: Return response
	elapsed := time.Since(start)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache", cacheStatus)
	w.Header().Set("X-Response-Time", elapsed.String())
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"product":       product,
		"cache":         cacheStatus,
		"response_time": elapsed.String(),
	})

	fmt.Printf("⏱️  Response time: %s (cache: %s)\n\n", elapsed, cacheStatus)
}

// updateProduct handles PUT /products/:id
// This shows CACHE INVALIDATION — the most important concept!
func (app *App) updateProduct(w http.ResponseWriter, r *http.Request, id int) {
	// Parse request body
	var body struct {
		Price float64 `json:"price"`
		Stock int     `json:"stock"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Step 1: Update in database
	product, err := app.db.UpdateProduct(id, body.Price, body.Stock)
	if err != nil {
		http.Error(w, fmt.Sprintf("Product %d not found", id), http.StatusNotFound)
		return
	}

	// Step 2: INVALIDATE the cache
	// This is CRITICAL — if we don't do this,
	// the old cached data would be served to users!
	// Like erasing a sticky note when information changes
	if err := app.cache.InvalidateProduct(id); err != nil {
		fmt.Println("Failed to invalidate cache:", err)
	}

	// Also invalidate the "all products" cache
	// Because it contains the old version of this product too
	app.cache.InvalidateAll()

	// Step 3: Return updated product
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"product": product,
		"message": "Product updated and cache invalidated",
	})

	fmt.Printf("✅ Product %d updated — cache invalidated\n\n", id)
}