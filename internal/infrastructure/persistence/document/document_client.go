// Package document provides document database client interfaces
package document

import (
	"context"
)

// DocumentClient provides document database operations
type DocumentClient interface {
	// Connect connects to the database
	Connect(ctx context.Context) error

	// Close closes the database connection
	Close() error

	// Ping checks if the database is accessible
	Ping(ctx context.Context) error

	// Insert inserts a document into a collection
	Insert(ctx context.Context, collection string, document map[string]interface{}) (string, error)

	// FindOne finds a single document by filter
	FindOne(ctx context.Context, collection string, filter map[string]interface{}) (map[string]interface{}, error)

	// Find finds documents by filter
	Find(ctx context.Context, collection string, filter map[string]interface{}, limit int) ([]map[string]interface{}, error)

	// Update updates documents matching a filter
	Update(ctx context.Context, collection string, filter map[string]interface{}, update map[string]interface{}) (int64, error)

	// Delete deletes documents matching a filter
	Delete(ctx context.Context, collection string, filter map[string]interface{}) (int64, error)

	// CreateIndex creates an index on a collection
	CreateIndex(ctx context.Context, collection string, keys map[string]int) error

	// IsConnected returns whether the client is connected
	IsConnected() bool
}
