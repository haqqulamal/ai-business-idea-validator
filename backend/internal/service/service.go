package service

import (
	"context"
	"fmt"
	"log"

	"ai-idea-validator/internal/ai"
	"ai-idea-validator/internal/repository"
	"ai-idea-validator/model"
)

// IdeaService handles business logic for ideas
type IdeaService struct {
	ideaRepo     *repository.IdeaRepository
	analysisRepo *repository.AnalysisResultRepository
	userRepo     *repository.UserRepository
	geminiClient *ai.GeminiClient
}

// NewIdeaService creates a new idea service
func NewIdeaService(geminiClient *ai.GeminiClient) *IdeaService {
	return &IdeaService{
		ideaRepo:     repository.NewIdeaRepository(),
		analysisRepo: repository.NewAnalysisResultRepository(),
		userRepo:     repository.NewUserRepository(),
		geminiClient: geminiClient,
	}
}

// AnalyzeIdea submits an idea and generates AI analysis
func (s *IdeaService) AnalyzeIdea(ctx context.Context, req *model.BusinessIdeaRequest) (*model.AnalysisResult, error) {
	log.Printf("Starting analysis for idea: %s", req.Title)
	
	// Create or get a default user (simplified approach)
	userID, err := s.userRepo.CreateUser()
	if err != nil {
		log.Printf("Error creating user: %v", err)
		return nil, fmt.Errorf("user creation failed: %w", err)
	}
	log.Printf("User created with ID: %d", userID)

	// Create the idea
	idea := &model.Idea{
		UserID:          userID,
		Title:           req.Title,
		Description:     req.Description,
		TargetMarket:    req.TargetMarket,
		EstimatedBudget: req.EstimatedBudget,
	}

	ideaID, err := s.ideaRepo.CreateIdea(idea)
	if err != nil {
		log.Printf("Error creating idea: %v", err)
		return nil, fmt.Errorf("idea creation failed: %w", err)
	}
	log.Printf("Idea saved with ID: %d", ideaID)

	// Generate AI analysis
	log.Printf("Calling Gemini API...")
	analysis, err := s.geminiClient.GenerateBusinessAnalysis(ctx, req)
	if err != nil {
		log.Printf("Error generating analysis: %v", err)
		return nil, fmt.Errorf("AI analysis generation failed: %w", err)
	}
	log.Printf("AI analysis received successfully")

	// Store analysis result
	result := &model.AnalysisResult{
		IdeaID:           ideaID,
		FeasibilityScore: analysis.FeasibilityScore,
		RawAIResponse:    *analysis,
	}

	resultID, err := s.analysisRepo.CreateAnalysisResult(result)
	if err != nil {
		log.Printf("Error storing analysis: %v", err)
		return nil, fmt.Errorf("storing analysis result failed: %w", err)
	}
	log.Printf("Analysis results stored with ID: %d", resultID)

	result.ID = resultID
	return result, nil
}

// GetIdeaWithAnalysis retrieves an idea and its analysis
func (s *IdeaService) GetIdeaWithAnalysis(ideaID int) (*model.Idea, *model.AnalysisResult, error) {
	idea, err := s.ideaRepo.GetIdeaByID(ideaID)
	if err != nil {
		return nil, nil, err
	}

	if idea == nil {
		return nil, nil, nil
	}

	analysis, err := s.analysisRepo.GetAnalysisResultByIdeaID(ideaID)
	if err != nil {
		return nil, nil, err
	}

	return idea, analysis, nil
}

// GetUserIdeas retrieves all ideas for a user
func (s *IdeaService) GetUserIdeas(userID int) ([]model.Idea, error) {
	return s.ideaRepo.GetAllIdeas(userID)
}

// GetAnalysisResult retrieves an analysis result
func (s *IdeaService) GetAnalysisResult(ideaID int) (*model.AnalysisResult, error) {
	return s.analysisRepo.GetAnalysisResultByIdeaID(ideaID)
}
