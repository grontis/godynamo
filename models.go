package main

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Movie represents a movie entity in the database
type Movie struct {
	Title string                 `dynamodbav:"title"`
	Year  int                    `dynamodbav:"year"`
	Info  map[string]interface{} `dynamodbav:"info"`
}

// GetTableName returns the table name for the Movie entity
func (m Movie) GetTableName() string {
	return "TestTable"
}

// GetKey returns the composite primary key of the movie in a format that can be
// sent to DynamoDB.
func (m Movie) GetKey() map[string]types.AttributeValue {
	title, err := attributevalue.Marshal(m.Title)
	if err != nil {
		panic(err)
	}
	year, err := attributevalue.Marshal(m.Year)
	if err != nil {
		panic(err)
	}
	return map[string]types.AttributeValue{"title": title, "year": year}
}

// GetKeyMap returns the key as a map of interface{} for generic database operations
func (m Movie) GetKeyMap() map[string]interface{} {
	return map[string]interface{}{
		"title": m.Title,
		"year":  m.Year,
	}
}

// String returns the title, year, rating, and plot of a movie, formatted for display
func (m Movie) String() string {
	return fmt.Sprintf("%v\n\tReleased: %v\n\tRating: %v\n\tPlot: %v\n",
		m.Title, m.Year, m.Info["rating"], m.Info["plot"])
}

// User represents a user entity in the database
// This demonstrates how the same DB instance can work with different types
type User struct {
	ID       string `dynamodbav:"id"`
	Username string `dynamodbav:"username"`
	Email    string `dynamodbav:"email"`
	Age      int    `dynamodbav:"age"`
}

// GetTableName returns the table name for the User entity
func (u User) GetTableName() string {
	return "UsersTable"
}

// GetKeyMap returns the key as a map of interface{} for generic database operations
func (u User) GetKeyMap() map[string]interface{} {
	return map[string]interface{}{
		"id": u.ID,
	}
}

// String returns a formatted string representation of the user
func (u User) String() string {
	return fmt.Sprintf("User: %s (ID: %s, Email: %s, Age: %d)",
		u.Username, u.ID, u.Email, u.Age)
}
