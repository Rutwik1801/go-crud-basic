package config

import (
	"fmt"
	"log"
	"os"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	"github.com/joho/godotenv"
)

var db *gorm.DB

// connect to the database
func Connect() {
	// Try to load .env file, but don't fail if it doesn't exist
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Warning: .env file not found", err)
	}

	// Get database credentials from environment variables
	USER := os.Getenv("DB_USER")
	PWD := os.Getenv("DB_PWD")
	PORT := os.Getenv("DB_PORT")
	HOST := os.Getenv("DB_HOST")
	NAME := os.Getenv("DB_NAME")

	// Build connection string using environment variables
	connectionString := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local", USER, PWD, HOST, PORT, NAME)
	d, err := gorm.Open("mysql", connectionString)
	if err != nil {
		panic(err)
	}
	db = d
}

// GetDB returns the database connection
func GetDB() *gorm.DB {
	return db
}
