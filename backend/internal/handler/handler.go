package handler

import (
	"log"
	"net/http"
	"strconv"

	"ai-idea-validator/internal/service"
	"ai-idea-validator/model"
	"github.com/gofiber/fiber/v2"
)

// IdeaHandler handles HTTP requests for ideas
type IdeaHandler struct {
	service *service.IdeaService
}

// NewIdeaHandler creates a new idea handler
func NewIdeaHandler(svc *service.IdeaService) *IdeaHandler {
	return &IdeaHandler{
		service: svc,
	}
}

// AnalyzeIdea handles POST /api/analyze
func (h *IdeaHandler) AnalyzeIdea(c *fiber.Ctx) error {
	var req model.BusinessIdeaRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Error parsing request: %v", err)
		return c.Status(http.StatusBadRequest).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	// Validate required fields
	if req.Title == "" || req.Description == "" {
		return c.Status(http.StatusBadRequest).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Title and description are required",
		})
	}

	// Generate analysis
	result, err := h.service.AnalyzeIdea(c.Context(), &req)
	if err != nil {
		log.Printf("Error analyzing idea: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Failed to generate analysis",
		})
	}

	return c.Status(http.StatusOK).JSON(model.ApiResponse{
		Success: true,
		Message: "Analysis completed successfully",
		Data:    result,
	})
}

// GetIdeas handles GET /api/ideas
func (h *IdeaHandler) GetIdeas(c *fiber.Ctx) error {
	userIDStr := c.Query("user_id", "1") // Default user ID for demo
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Invalid user_id",
		})
	}

	ideas, err := h.service.GetUserIdeas(userID)
	if err != nil {
		log.Printf("Error getting ideas: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Failed to retrieve ideas",
		})
	}

	if ideas == nil {
		ideas = []model.Idea{}
	}

	return c.Status(http.StatusOK).JSON(model.ApiResponse{
		Success: true,
		Message: "Ideas retrieved successfully",
		Data:    ideas,
	})
}

// GetIdeaDetail handles GET /api/ideas/:id
func (h *IdeaHandler) GetIdeaDetail(c *fiber.Ctx) error {
	idStr := c.Params("id")
	ideaID, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Invalid idea ID",
		})
	}

	idea, analysis, err := h.service.GetIdeaWithAnalysis(ideaID)
	if err != nil {
		log.Printf("Error getting idea detail: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Failed to retrieve idea",
		})
	}

	if idea == nil {
		return c.Status(http.StatusNotFound).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Idea not found",
		})
	}

	detail := fiber.Map{
		"idea":     idea,
		"analysis": analysis,
	}

	return c.Status(http.StatusOK).JSON(model.ApiResponse{
		Success: true,
		Message: "Idea details retrieved successfully",
		Data:    detail,
	})
}

// GetAnalysis handles GET /api/ideas/:id/analysis
func (h *IdeaHandler) GetAnalysis(c *fiber.Ctx) error {
	idStr := c.Params("id")
	ideaID, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Invalid idea ID",
		})
	}

	analysis, err := h.service.GetAnalysisResult(ideaID)
	if err != nil {
		log.Printf("Error getting analysis: %v", err)
		return c.Status(http.StatusInternalServerError).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Failed to retrieve analysis",
		})
	}

	if analysis == nil {
		return c.Status(http.StatusNotFound).JSON(model.ErrorResponse{
			Success: false,
			Error:   "Analysis not found",
		})
	}

	return c.Status(http.StatusOK).JSON(model.ApiResponse{
		Success: true,
		Message: "Analysis retrieved successfully",
		Data:    analysis,
	})
}

// HealthCheck handles GET /health
func HealthCheck(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status": "ok",
		"message": "API is running",
	})
}
