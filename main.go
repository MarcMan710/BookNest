package main

import (
	"booknest-api/database"
	"booknest-api/routes"
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	// Initialize database connection
	db := database.Connect()
	defer db.Close()

	// Setup routes
	r := routes.SetupRoutes(db)

	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
} 