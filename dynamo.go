package main

import (
	"context"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// DynamoTableConfig defines the configuration for a DynamoDB table
type DynamoTableConfig struct {
	TableName        string
	PartitionKey     string
	PartitionKeyType types.ScalarAttributeType
	SortKey          *string
	SortKeyType      *types.ScalarAttributeType
	BillingMode      types.BillingMode
	WaitTimeout      time.Duration
}

// GetTableName implements TableConfig interface
func (c DynamoTableConfig) GetTableName() string {
	return c.TableName
}

// DynamoDB is a non-generic struct with generic methods
// This allows a single instance to work with multiple entity types
type DynamoDB struct {
	client *dynamodb.Client
}

// NewDynamoDB creates a new DynamoDB instance with the given client
func NewDynamoDB(client *dynamodb.Client) *DynamoDB {
	return &DynamoDB{
		client: client,
	}
}

// CreateTable creates a DynamoDB table based on the configuration
func (db *DynamoDB) CreateTable(ctx context.Context, config TableConfig) error {
	dynamoConfig, ok := config.(DynamoTableConfig)
	if !ok {
		log.Printf("Invalid config type for DynamoDB")
		return nil
	}

	// Set defaults
	if dynamoConfig.BillingMode == "" {
		dynamoConfig.BillingMode = types.BillingModePayPerRequest
	}
	if dynamoConfig.WaitTimeout == 0 {
		dynamoConfig.WaitTimeout = 5 * time.Minute
	}

	log.Printf("Creating table: %v...", dynamoConfig.TableName)

	// Build attribute definitions
	attributeDefinitions := []types.AttributeDefinition{
		{
			AttributeName: aws.String(dynamoConfig.PartitionKey),
			AttributeType: dynamoConfig.PartitionKeyType,
		},
	}

	// Build key schema
	keySchema := []types.KeySchemaElement{
		{
			AttributeName: aws.String(dynamoConfig.PartitionKey),
			KeyType:       types.KeyTypeHash,
		},
	}

	// Add sort key if provided
	if dynamoConfig.SortKey != nil && dynamoConfig.SortKeyType != nil {
		attributeDefinitions = append(attributeDefinitions, types.AttributeDefinition{
			AttributeName: dynamoConfig.SortKey,
			AttributeType: *dynamoConfig.SortKeyType,
		})
		keySchema = append(keySchema, types.KeySchemaElement{
			AttributeName: dynamoConfig.SortKey,
			KeyType:       types.KeyTypeRange,
		})
	}

	_, err := db.client.CreateTable(ctx, &dynamodb.CreateTableInput{
		AttributeDefinitions: attributeDefinitions,
		KeySchema:            keySchema,
		TableName:            aws.String(dynamoConfig.TableName),
		BillingMode:          dynamoConfig.BillingMode,
	})
	if err != nil {
		log.Printf("Couldn't create table %v. Here's why: %v\n", dynamoConfig.TableName, err)
		return err
	}

	// Wait for table to be created
	waiter := dynamodb.NewTableExistsWaiter(db.client)
	err = waiter.Wait(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(dynamoConfig.TableName),
	}, dynamoConfig.WaitTimeout)
	if err != nil {
		log.Printf("Wait for table exists failed. Here's why: %v\n", err)
		return err
	}

	log.Printf("Successfully created table: %v", dynamoConfig.TableName)
	return nil
}

// DeleteTable deletes the DynamoDB table
func (db *DynamoDB) DeleteTable(ctx context.Context, tableName string) error {
	log.Printf("Deleting table: %v...", tableName)

	_, err := db.client.DeleteTable(ctx, &dynamodb.DeleteTableInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		log.Printf("Couldn't delete table %v. Here's why: %v\n", tableName, err)
		return err
	}

	log.Printf("Successfully deleted table: %v", tableName)
	return nil
}

// ListTables lists all DynamoDB tables
func (db *DynamoDB) ListTables(ctx context.Context) ([]string, error) {
	log.Println("Listing DynamoDB tables...")

	var tableNames []string
	input := &dynamodb.ListTablesInput{}

	for {
		result, err := db.client.ListTables(ctx, input)
		if err != nil {
			log.Println(err.Error())
			return nil, err
		}

		tableNames = append(tableNames, result.TableNames...)

		input.ExclusiveStartTableName = result.LastEvaluatedTableName
		if result.LastEvaluatedTableName == nil {
			break
		}
	}

	log.Printf("%d tables found", len(tableNames))
	for _, name := range tableNames {
		log.Println(name)
	}

	return tableNames, nil
}

// PutItem adds or updates an item in the DynamoDB table (generic function)
// Use as: PutItem(ctx, db, item)
func PutItem[T Entity](ctx context.Context, db *DynamoDB, item T) error {
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		log.Printf("Couldn't marshal item. Here's why: %v\n", err)
		return err
	}

	tableName := item.GetTableName()
	_, err = db.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      av,
	})
	if err != nil {
		log.Printf("Couldn't add item to table. Here's why: %v\n", err)
		return err
	}

	log.Printf("Successfully added item to table %v", tableName)
	return nil
}

// GetItem retrieves an item from the DynamoDB table by its key (generic function)
// Use as: GetItem[Movie](ctx, db, tableName, key)
func GetItem[T Entity](ctx context.Context, db *DynamoDB, tableName string, key map[string]interface{}) (*T, error) {
	// Marshal the key
	avKey, err := attributevalue.MarshalMap(key)
	if err != nil {
		log.Printf("Couldn't marshal key. Here's why: %v\n", err)
		return nil, err
	}

	result, err := db.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key:       avKey,
	})
	if err != nil {
		log.Printf("Couldn't get item. Here's why: %v\n", err)
		return nil, err
	}

	if result.Item == nil {
		return nil, nil
	}

	var item T
	err = attributevalue.UnmarshalMap(result.Item, &item)
	if err != nil {
		log.Printf("Couldn't unmarshal item. Here's why: %v\n", err)
		return nil, err
	}

	return &item, nil
}

// DeleteItem removes an item from the DynamoDB table
func (db *DynamoDB) DeleteItem(ctx context.Context, tableName string, key map[string]interface{}) error {
	// Marshal the key
	avKey, err := attributevalue.MarshalMap(key)
	if err != nil {
		log.Printf("Couldn't marshal key. Here's why: %v\n", err)
		return err
	}

	_, err = db.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(tableName),
		Key:       avKey,
	})
	if err != nil {
		log.Printf("Couldn't delete item. Here's why: %v\n", err)
		return err
	}

	log.Printf("Successfully deleted item from table %v", tableName)
	return nil
}

// Scan retrieves all items from the DynamoDB table (generic function)
// Use as: Scan[Movie](ctx, db, tableName)
func Scan[T Entity](ctx context.Context, db *DynamoDB, tableName string) ([]T, error) {
	log.Printf("Scanning table: %v...", tableName)

	var items []T
	input := &dynamodb.ScanInput{
		TableName: aws.String(tableName),
	}

	for {
		result, err := db.client.Scan(ctx, input)
		if err != nil {
			log.Printf("Couldn't scan table. Here's why: %v\n", err)
			return nil, err
		}

		var pageItems []T
		err = attributevalue.UnmarshalListOfMaps(result.Items, &pageItems)
		if err != nil {
			log.Printf("Couldn't unmarshal items. Here's why: %v\n", err)
			return nil, err
		}

		items = append(items, pageItems...)

		input.ExclusiveStartKey = result.LastEvaluatedKey
		if result.LastEvaluatedKey == nil {
			break
		}
	}

	log.Printf("Successfully scanned %d items from table %v", len(items), tableName)
	return items, nil
}
