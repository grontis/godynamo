package godynamo

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Entity represents any type that can provide its table name.
// Implement this interface for your DynamoDB entities to work with generic operations.
type Entity interface {
	GetTableName() string
}

// TableConfig defines the configuration for creating a DynamoDB table.
type TableConfig struct {
	TableName        string
	PartitionKey     string
	PartitionKeyType types.ScalarAttributeType
	SortKey          *string
	SortKeyType      *types.ScalarAttributeType
	BillingMode      types.BillingMode
	WaitTimeout      time.Duration
}

// GetTableName implements the table name accessor.
func (c TableConfig) GetTableName() string {
	return c.TableName
}

// Client defines the interface for DynamoDB operations.
// This allows for mocking and testing of DynamoDB interactions.
type Client interface {
	// CreateTable creates a table in DynamoDB with the given configuration
	CreateTable(ctx context.Context, config TableConfig) error

	// DeleteTable deletes a table from DynamoDB
	DeleteTable(ctx context.Context, tableName string) error

	// ListTables lists all tables in DynamoDB
	ListTables(ctx context.Context) ([]string, error)

	// PutItem adds or updates an item in DynamoDB
	PutItem(ctx context.Context, item Entity) error

	// GetItem retrieves an item from DynamoDB by its key
	GetItem(ctx context.Context, tableName string, key map[string]any, result any) error

	// DeleteItem removes an item from DynamoDB
	DeleteItem(ctx context.Context, tableName string, key map[string]any) error

	// Scan retrieves all items from a table
	Scan(ctx context.Context, tableName string, results any) error
}
