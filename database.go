package main

import (
	"context"
)

// Entity represents any type that can provide its table name
type Entity interface {
	GetTableName() string
}

// Database defines the interface for database operations
// This allows a single database instance to work with multiple entity types
type Database interface {
	// CreateTable creates a table in the database with the given configuration
	CreateTable(ctx context.Context, config TableConfig) error

	// DeleteTable deletes a table from the database
	DeleteTable(ctx context.Context, tableName string) error

	// ListTables lists all tables in the database
	ListTables(ctx context.Context) ([]string, error)

	// PutItem adds or updates an item in the database
	PutItem(ctx context.Context, item Entity) error

	// GetItem retrieves an item from the database by its key
	GetItem(ctx context.Context, tableName string, key map[string]interface{}, result Entity) error

	// DeleteItem removes an item from the database
	DeleteItem(ctx context.Context, tableName string, key map[string]interface{}) error

	// Scan retrieves all items from the table
	Scan(ctx context.Context, tableName string, results interface{}) error
}

// TableConfig defines the configuration for creating a database table
type TableConfig interface {
	GetTableName() string
}
