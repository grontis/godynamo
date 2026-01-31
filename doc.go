// Package godynamo provides a modern, type-safe interface for working with AWS DynamoDB.
//
// GoDynamo simplifies DynamoDB operations by providing generic functions and clean abstractions
// while maintaining the full power and flexibility of the AWS SDK.
//
// # Basic Usage
//
// Create a client and perform operations:
//
//	ctx := context.Background()
//	cfg, _ := config.LoadDefaultConfig(ctx)
//	client := dynamodb.NewFromConfig(cfg)
//	db := godynamo.New(client)
//
//	// Put an item
//	err := godynamo.PutItem(ctx, db, myEntity)
//
//	// Get an item
//	item, err := godynamo.GetItem[MyType](ctx, db, "TableName", keyMap)
//
// # Entity Interface
//
// Types must implement the Entity interface to work with generic functions:
//
//	type Movie struct {
//	    Title string `dynamodbav:"title"`
//	    Year  int    `dynamodbav:"year"`
//	}
//
//	func (m Movie) GetTableName() string {
//	    return "MoviesTable"
//	}
//
// # Table Management
//
// Create and manage tables:
//
//	config := godynamo.TableConfig{
//	    TableName:        "MyTable",
//	    PartitionKey:     "id",
//	    PartitionKeyType: types.ScalarAttributeTypeS,
//	}
//	err := db.CreateTable(ctx, config)
//
// # Error Handling
//
// All operations return errors with proper context:
//
//	if err := godynamo.PutItem(ctx, db, item); err != nil {
//	    // Handle error with full context
//	    log.Printf("Failed to put item: %v", err)
//	}
package godynamo
