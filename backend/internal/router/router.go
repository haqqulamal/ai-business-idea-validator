package router

import (
	"ai-idea-validator/internal/handler"
	"ai-idea-validator/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// SetupRoutes configures all API routes
func SetupRoutes(app *fiber.App, svc *service.IdeaService) {
	// Middleware
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Content-Type,Authorization",
		ExposeHeaders:    "Content-Type",
		MaxAge:           3600,
	}))

	// Create handler
	ideaHandler := handler.NewIdeaHandler(svc)

	// Public routes
	app.Get("/health", handler.HealthCheck)

	// API routes
	api := app.Group("/api")
	api.Post("/analyze", ideaHandler.AnalyzeIdea)
	api.Get("/ideas", ideaHandler.GetIdeas)
	api.Get("/ideas/:id", ideaHandler.GetIdeaDetail)
	api.Get("/ideas/:id/analysis", ideaHandler.GetAnalysis)
}
