package main

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func main() {
	ctx := context.Background()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("Failed to load AWS config: %v", err)
	}

	dynamoDbClient := dynamodb.NewFromConfig(cfg)
	db := NewDynamoDB(dynamoDbClient)

	movieTableConfig := DynamoTableConfig{
		TableName:        "TestTable",
		PartitionKey:     "year",
		PartitionKeyType: types.ScalarAttributeTypeN,
		SortKey:          stringPtr("title"),
		SortKeyType:      scalarAttributeTypePtr(types.ScalarAttributeTypeS),
	}

	if err := db.CreateTable(ctx, movieTableConfig); err != nil {
		log.Printf("Failed to create table: %v", err)
	}

	if _, err := db.ListTables(ctx); err != nil {
		log.Printf("Failed to list tables: %v", err)
	}

	testMovie := Movie{
		Title: "Test Movie",
		Year:  2004,
		Info: map[string]any{
			"rating": 8.5,
			"plot":   "An amazing test movie",
		},
	}

	if err := PutItem(ctx, db, testMovie); err != nil {
		log.Printf("Failed to add movie: %v", err)
	}

	retrievedMovie, err := GetItem[Movie](ctx, db, testMovie.GetTableName(), testMovie.GetKeyMap())
	if err != nil {
		log.Printf("Failed to get movie: %v", err)
	} else if retrievedMovie != nil {
		log.Printf("Retrieved movie: %v", *retrievedMovie)
	}

	movies, err := Scan[Movie](ctx, db, testMovie.GetTableName())
	if err != nil {
		log.Printf("Failed to scan movies: %v", err)
	} else {
		log.Printf("Found %d movies", len(movies))
	}

	if err := db.DeleteTable(ctx, movieTableConfig.TableName); err != nil {
		log.Printf("Failed to delete table: %v", err)
	}
}

func stringPtr(s string) *string {
	return &s
}

func scalarAttributeTypePtr(t types.ScalarAttributeType) *types.ScalarAttributeType {
	return &t
}
