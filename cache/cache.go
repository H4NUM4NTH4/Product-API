package cache

import (
	"encoding/json"
	"fmt"
	"product-api/models"
	"product-api/redis"
)

// Cache handles all Redis caching operations
// Think of it like a smart middleman between your API and database
// It always checks Redis first before hitting the database
type Cache struct {
	client *redis.Client
	ttl    int // how long to cache in seconds
}

// NewCache creates a new cache with given TTL
// ttl = Time To Live — how long cached data stays fresh
func NewCache(client *redis.Client, ttl int) *Cache {
	return &Cache{
		client: client,
		ttl:    ttl,
	}
}

// productKey builds the Redis key for a product
// Convention: "product:1", "product:2", etc.
// Like a naming rule — always consistent
func productKey(id int) string {
	return fmt.Sprintf("product:%d", id)
}

// allProductsKey is the Redis key for the full product list
const allProductsKey = "products:all"

// GetProduct tries to get a product from cache
// Returns nil if not in cache (cache miss)
//
// The flow:
// 1. Build the key "product:1"
// 2. GET from Redis
// 3. If found → decode JSON → return product (CACHE HIT)
// 4. If not found → return nil (CACHE MISS → caller queries DB)
func (c *Cache) GetProduct(id int) (*models.Product, error) {
	key := productKey(id)

	// Try to get from Redis
	// Remember GET from Layer 4 of our Redis clone!
	data, err := c.client.Get(key)
	if err != nil {
		return nil, err
	}

	// Empty string means key doesn't exist in Redis
	// This is a CACHE MISS
	if data == "" {
		return nil, nil // nil means "not in cache"
	}

	// Key exists! Decode the JSON back into a Product struct
	// This is a CACHE HIT
	var product models.Product
	if err := json.Unmarshal([]byte(data), &product); err != nil {
		return nil, fmt.Errorf("failed to decode cached product: %w", err)
	}

	fmt.Printf("⚡ Cache HIT  for product:%d\n", id)
	return &product, nil
}

// SetProduct stores a product in cache as JSON
// Called after a DB query — store result so next request is fast
//
// The flow:
// 1. Convert Product struct → JSON string
// 2. SETEX product:1 <ttl> <json>
// 3. Key auto-expires after ttl seconds
func (c *Cache) SetProduct(product *models.Product) error {
	key := productKey(product.ID)

	// Convert Product struct to JSON string
	// Like objectMapper.writeValueAsString(product) in Java
	data, err := json.Marshal(product)
	if err != nil {
		return fmt.Errorf("failed to encode product: %w", err)
	}

	// Store in Redis with TTL
	// After c.ttl seconds, key expires automatically
	// No stale data forever!
	err = c.client.SetEx(key, string(data), c.ttl)
	if err != nil {
		return fmt.Errorf("failed to cache product: %w", err)
	}

	fmt.Printf("💾 Cache SET  for product:%d (TTL: %ds)\n", product.ID, c.ttl)
	return nil
}

// InvalidateProduct deletes a product from cache
// CRITICAL: called when product data changes
// If we don't invalidate, users see stale/wrong data!
//
// Example:
// Product price changes from ₹134900 to ₹129900
// Without invalidation → cache still shows ₹134900 → user angry!
// With invalidation → cache deleted → next request fetches new price
func (c *Cache) InvalidateProduct(id int) error {
	key := productKey(id)
	err := c.client.Del(key)
	if err != nil {
		return fmt.Errorf("failed to invalidate cache: %w", err)
	}
	fmt.Printf("🗑️  Cache INVALIDATED for product:%d\n", id)
	return nil
}

// GetAllProducts tries to get all products from cache
func (c *Cache) GetAllProducts() ([]*models.Product, error) {
	data, err := c.client.Get(allProductsKey)
	if err != nil {
		return nil, err
	}

	if data == "" {
		return nil, nil // cache miss
	}

	var products []*models.Product
	if err := json.Unmarshal([]byte(data), &products); err != nil {
		return nil, fmt.Errorf("failed to decode cached products: %w", err)
	}

	fmt.Println("⚡ Cache HIT  for all products")
	return products, nil
}

// SetAllProducts stores all products in cache
func (c *Cache) SetAllProducts(products []*models.Product) error {
	data, err := json.Marshal(products)
	if err != nil {
		return fmt.Errorf("failed to encode products: %w", err)
	}

	err = c.client.SetEx(allProductsKey, string(data), c.ttl)
	if err != nil {
		return fmt.Errorf("failed to cache products: %w", err)
	}

	fmt.Printf("💾 Cache SET  for all products (TTL: %ds)\n", c.ttl)
	return nil
}

// InvalidateAll clears ALL product cache
// Called when multiple products change (like a sale starts)
func (c *Cache) InvalidateAll() error {
	err := c.client.Del(allProductsKey)
	if err != nil {
		return err
	}
	fmt.Println("🗑️  Cache INVALIDATED for all products")
	return nil
}