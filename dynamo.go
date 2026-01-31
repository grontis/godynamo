package godynamo

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// DynamoDB is the main client for interacting with AWS DynamoDB.
// It provides both generic and type-safe methods for DynamoDB operations.
type DynamoDB struct {
	client *dynamodb.Client
}

// New creates a new DynamoDB client with the given AWS DynamoDB client.
func New(client *dynamodb.Client) *DynamoDB {
	return &DynamoDB{
		client: client,
	}
}

// CreateTable creates a DynamoDB table based on the configuration.
// It will wait for the table to be active before returning.
func (db *DynamoDB) CreateTable(ctx context.Context, config TableConfig) error {
	if config.BillingMode == "" {
		config.BillingMode = types.BillingModePayPerRequest
	}
	if config.WaitTimeout == 0 {
		config.WaitTimeout = 5 * time.Minute
	}

	attributeDefinitions := []types.AttributeDefinition{
		{
			AttributeName: aws.String(config.PartitionKey),
			AttributeType: config.PartitionKeyType,
		},
	}

	keySchema := []types.KeySchemaElement{
		{
			AttributeName: aws.String(config.PartitionKey),
			KeyType:       types.KeyTypeHash,
		},
	}

	if config.SortKey != nil && config.SortKeyType != nil {
		attributeDefinitions = append(attributeDefinitions, types.AttributeDefinition{
			AttributeName: config.SortKey,
			AttributeType: *config.SortKeyType,
		})
		keySchema = append(keySchema, types.KeySchemaElement{
			AttributeName: config.SortKey,
			KeyType:       types.KeyTypeRange,
		})
	}

	_, err := db.client.CreateTable(ctx, &dynamodb.CreateTableInput{
		AttributeDefinitions: attributeDefinitions,
		KeySchema:            keySchema,
		TableName:            aws.String(config.TableName),
		BillingMode:          config.BillingMode,
	})
	if err != nil {
		return fmt.Errorf("failed to create table %s: %w", config.TableName, err)
	}

	// Wait for table to be created
	waiter := dynamodb.NewTableExistsWaiter(db.client)
	err = waiter.Wait(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(config.TableName),
	}, config.WaitTimeout)
	if err != nil {
		return fmt.Errorf("failed waiting for table %s to be created: %w", config.TableName, err)
	}

	return nil
}

// DeleteTable deletes the DynamoDB table.
func (db *DynamoDB) DeleteTable(ctx context.Context, tableName string) error {
	_, err := db.client.DeleteTable(ctx, &dynamodb.DeleteTableInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		return fmt.Errorf("failed to delete table %s: %w", tableName, err)
	}

	return nil
}

// ListTables lists all DynamoDB tables in the account.
func (db *DynamoDB) ListTables(ctx context.Context) ([]string, error) {
	var tableNames []string
	input := &dynamodb.ListTablesInput{}

	for {
		result, err := db.client.ListTables(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("failed to list tables: %w", err)
		}

		tableNames = append(tableNames, result.TableNames...)

		input.ExclusiveStartTableName = result.LastEvaluatedTableName
		if result.LastEvaluatedTableName == nil {
			break
		}
	}

	return tableNames, nil
}

// PutItem adds or updates an item in the DynamoDB table.
// The item must implement the Entity interface.
//
// Example:
//
//	err := godynamo.PutItem(ctx, db, movie)
func PutItem[T Entity](ctx context.Context, db *DynamoDB, item T) error {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("failed to marshal item: %w", err)
	}

	tableName := item.GetTableName()
	_, err = db.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to put item in table %s: %w", tableName, err)
	}

	return nil
}

// GetItem retrieves an item from the DynamoDB table by its key.
// Returns nil if the item is not found.
//
// Example:
//
//	movie, err := godynamo.GetItem[Movie](ctx, db, "movies", map[string]any{"id": "123"})
func GetItem[T Entity](ctx context.Context, db *DynamoDB, tableName string, key map[string]any) (*T, error) {
	// Marshal the key
	avKey, err := attributevalue.MarshalMap(key)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal key: %w", err)
	}

	result, err := db.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key:       avKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get item from table %s: %w", tableName, err)
	}

	if result.Item == nil {
		return nil, nil
	}

	var item T
	err = attributevalue.UnmarshalMap(result.Item, &item)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal item: %w", err)
	}

	return &item, nil
}

// DeleteItem removes an item from the DynamoDB table.
func (db *DynamoDB) DeleteItem(ctx context.Context, tableName string, key map[string]any) error {
	// Marshal the key
	avKey, err := attributevalue.MarshalMap(key)
	if err != nil {
		return fmt.Errorf("failed to marshal key: %w", err)
	}

	_, err = db.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(tableName),
		Key:       avKey,
	})
	if err != nil {
		return fmt.Errorf("failed to delete item from table %s: %w", tableName, err)
	}

	return nil
}

// Scan retrieves all items from the DynamoDB table.
// This operation can be expensive for large tables.
//
// Example:
//
//	movies, err := godynamo.Scan[Movie](ctx, db, "movies")
func Scan[T Entity](ctx context.Context, db *DynamoDB, tableName string) ([]T, error) {
	var items []T
	input := &dynamodb.ScanInput{
		TableName: aws.String(tableName),
	}

	for {
		result, err := db.client.Scan(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("failed to scan table %s: %w", tableName, err)
		}

		var pageItems []T
		err = attributevalue.UnmarshalListOfMaps(result.Items, &pageItems)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal items: %w", err)
		}

		items = append(items, pageItems...)

		input.ExclusiveStartKey = result.LastEvaluatedKey
		if result.LastEvaluatedKey == nil {
			break
		}
	}

	return items, nil
}

// QueryInput provides options for querying DynamoDB.
type QueryInput struct {
	// TableName is the name of the table to query
	TableName string

	// KeyConditionExpression defines the partition key and optional sort key conditions.
	// Example: "PK = :pk AND SK BEGINS_WITH :sk"
	KeyConditionExpression string

	// ExpressionAttributeValues contains the values for the placeholders in KeyConditionExpression.
	// Example: map[string]any{":pk": "USER#123", ":sk": "ORDER#"}
	ExpressionAttributeValues map[string]any

	// ExpressionAttributeNames contains the attribute name substitutions.
	// Use this when attribute names conflict with DynamoDB reserved words.
	// Example: map[string]string{"#name": "name"}
	ExpressionAttributeNames map[string]string

	// FilterExpression applies additional filtering after the query.
	// Note: Filtered items still consume read capacity.
	FilterExpression *string

	// Limit specifies the maximum number of items to return.
	Limit *int32

	// ScanIndexForward specifies the order for index traversal.
	// True for ascending order, false for descending order.
	ScanIndexForward *bool

	// IndexName is the name of the secondary index to query (if applicable).
	IndexName *string
}

// Query retrieves items from a DynamoDB table using a key condition.
// This is more efficient than Scan for retrieving specific items.
//
// Example:
//
//	input := godynamo.QueryInput{
//	    TableName:              "Movies",
//	    KeyConditionExpression: "year = :year",
//	    ExpressionAttributeValues: map[string]any{
//	        ":year": 1999,
//	    },
//	}
//	movies, err := godynamo.Query[Movie](ctx, db, input)
func Query[T Entity](ctx context.Context, db *DynamoDB, input QueryInput) ([]T, error) {
	// Marshal expression attribute values
	var expressionAttributeValues map[string]types.AttributeValue
	if input.ExpressionAttributeValues != nil {
		av, err := attributevalue.MarshalMap(input.ExpressionAttributeValues)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal expression attribute values: %w", err)
		}
		expressionAttributeValues = av
	}

	// Build expression attribute names
	var expressionAttributeNames map[string]string
	if input.ExpressionAttributeNames != nil {
		expressionAttributeNames = input.ExpressionAttributeNames
	}

	var items []T
	queryInput := &dynamodb.QueryInput{
		TableName:                 aws.String(input.TableName),
		KeyConditionExpression:    aws.String(input.KeyConditionExpression),
		ExpressionAttributeValues: expressionAttributeValues,
	}

	if expressionAttributeNames != nil {
		queryInput.ExpressionAttributeNames = expressionAttributeNames
	}
	if input.FilterExpression != nil {
		queryInput.FilterExpression = input.FilterExpression
	}
	if input.Limit != nil {
		queryInput.Limit = input.Limit
	}
	if input.ScanIndexForward != nil {
		queryInput.ScanIndexForward = input.ScanIndexForward
	}
	if input.IndexName != nil {
		queryInput.IndexName = input.IndexName
	}

	for {
		result, err := db.client.Query(ctx, queryInput)
		if err != nil {
			return nil, fmt.Errorf("failed to query table %s: %w", input.TableName, err)
		}

		var pageItems []T
		err = attributevalue.UnmarshalListOfMaps(result.Items, &pageItems)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal items: %w", err)
		}

		items = append(items, pageItems...)

		queryInput.ExclusiveStartKey = result.LastEvaluatedKey
		if result.LastEvaluatedKey == nil {
			break
		}
	}

	return items, nil
}
