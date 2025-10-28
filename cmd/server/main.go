// Package main представляет собой простое REST API для работы с текстовыми записями
// @title Simple Text API
// @version 1.0
// @description REST API для сохранения и получения текстовых данных с использованием PostgreSQL
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @query.collection.format multi

package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

var db *sql.DB

func main() {
	err := setupDatabase()
	if err != nil {
		log.Fatalf("Failed to setup database: %v", err)
	}
	defer db.Close()

	router := gin.Default()

	url := ginSwagger.URL("/docs/swagger.json") // указываем правильный путь
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, url))

	router.Static("/docs", "./docs")

	//router.POST("/text", postText(db))
	//router.GET("/text/:id", getText(db))

	//log.Println("Server running on http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

// setupDatabase инициализирует подключение к PostgreSQL и создает таблицу если необходимо
func setupDatabase() error {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Println("DATABASE_URL not set, using default connection string.")
		connStr = "user=postgres password=mysecretpassword dbname=simpleapp sslmode=disable port=1200"
	}

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("error opening database: %w", err)
	}

	if err = db.Ping(); err != nil {
		return fmt.Errorf("error pinging database: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL!")

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS texts (
		id SERIAL PRIMARY KEY,
		content TEXT NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("error creating table: %w", err)
	}

	log.Println("Database table 'texts' ensured.")
	return nil
}
