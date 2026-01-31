package main

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/grontis/godynamo"
)

// Movie represents a movie entity
type Movie struct {
	Title string         `dynamodbav:"title"`
	Year  int            `dynamodbav:"year"`
	Info  map[string]any `dynamodbav:"info"`
}

// GetTableName returns the table name for the Movie entity
func (m Movie) GetTableName() string {
	return "MoviesTable"
}

func main() {
	ctx := context.Background()

	// Load AWS configuration
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("Failed to load AWS config: %v", err)
	}

	// Create DynamoDB client
	dynamoDbClient := dynamodb.NewFromConfig(cfg)
	db := godynamo.New(dynamoDbClient)

	// Define table configuration
	movieTableConfig := godynamo.TableConfig{
		TableName:        "MoviesTable",
		PartitionKey:     "year",
		PartitionKeyType: types.ScalarAttributeTypeN,
		SortKey:          stringPtr("title"),
		SortKeyType:      scalarAttributeTypePtr(types.ScalarAttributeTypeS),
	}

	// Create table
	if err := db.CreateTable(ctx, movieTableConfig); err != nil {
		log.Printf("Failed to create table: %v", err)
	} else {
		log.Println("Table created successfully")
	}

	// List tables
	tables, err := db.ListTables(ctx)
	if err != nil {
		log.Printf("Failed to list tables: %v", err)
	} else {
		log.Printf("Tables: %v", tables)
	}

	// Add a movie
	testMovie := Movie{
		Title: "The Matrix",
		Year:  1999,
		Info: map[string]any{
			"rating": 8.7,
			"plot":   "A computer hacker learns about the true nature of reality",
		},
	}

	if err := godynamo.PutItem(ctx, db, testMovie); err != nil {
		log.Printf("Failed to add movie: %v", err)
	} else {
		log.Println("Movie added successfully")
	}

	// Retrieve the movie
	retrievedMovie, err := godynamo.GetItem[Movie](ctx, db, testMovie.GetTableName(), map[string]any{
		"year":  1999,
		"title": "The Matrix",
	})
	if err != nil {
		log.Printf("Failed to get movie: %v", err)
	} else if retrievedMovie != nil {
		log.Printf("Retrieved movie: %s (%d) - Rating: %v", retrievedMovie.Title, retrievedMovie.Year, retrievedMovie.Info["rating"])
	}

	// Scan all movies
	movies, err := godynamo.Scan[Movie](ctx, db, testMovie.GetTableName())
	if err != nil {
		log.Printf("Failed to scan movies: %v", err)
	} else {
		log.Printf("Found %d movies", len(movies))
		for _, m := range movies {
			log.Printf("  - %s (%d)", m.Title, m.Year)
		}
	}

	// Clean up - delete the table
	if err := db.DeleteTable(ctx, movieTableConfig.TableName); err != nil {
		log.Printf("Failed to delete table: %v", err)
	} else {
		log.Println("Table deleted successfully")
	}
}

func stringPtr(s string) *string {
	return &s
}

func scalarAttributeTypePtr(t types.ScalarAttributeType) *types.ScalarAttributeType {
	return &t
}
