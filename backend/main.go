package main

import (
	"fmt"
	"log"
	"os"

	"ai-idea-validator/internal/ai"
	"ai-idea-validator/internal/router"
	"ai-idea-validator/internal/service"
	"ai-idea-validator/pkg/database"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	_ = godotenv.Load()

	// Get configuration from environment
	geminiKey := os.Getenv("GEMINI_API_KEY")
	if geminiKey == "" {
		log.Fatal("GEMINI_API_KEY environment variable is not set")
	}

	geminiModel := os.Getenv("GEMINI_MODEL")
	if geminiModel == "" {
		geminiModel = "gemini-1.5-flash"
	}

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}

	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}

	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		dbPassword = "postgres"
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "ai_validator"
	}

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	// Build database URL
	dbURL := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	// Connect to database
	if err := database.ConnectDB(dbURL); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.CloseDB()

	// Initialize database tables
	if err := database.InitTables(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize Gemini client
	geminiClient, err := ai.NewGeminiClient(geminiKey, geminiModel)
	if err != nil {
		log.Fatalf("Failed to initialize Gemini client: %v", err)
	}
	defer geminiClient.Close()

	// Create service
	ideaService := service.NewIdeaService(geminiClient)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "AI Business Idea Validator v1.0.0",
	})

	// Setup routes
	router.SetupRoutes(app, ideaService)

	// Start server
	log.Printf("Starting AI Business Idea Validator on :%s", serverPort)
	if err := app.Listen(":" + serverPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}