package model

import "time"

// BusinessIdeaRequest is the input from the user
type BusinessIdeaRequest struct {
	Title            string `json:"title" binding:"required"`
	Description      string `json:"description" binding:"required"`
	TargetMarket     string `json:"target_market"`
	EstimatedBudget  *int   `json:"estimated_budget"`
}

// Idea represents a business idea in the database
type Idea struct {
	ID               int       `json:"id"`
	UserID           int       `json:"user_id"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	TargetMarket     string    `json:"target_market"`
	EstimatedBudget  *int      `json:"estimated_budget"`
	CreatedAt        time.Time `json:"created_at"`
}

// SWOT represents strengths, weaknesses, opportunities, and threats
type SWOT struct {
	Strengths     []string `json:"strengths"`
	Weaknesses    []string `json:"weaknesses"`
	Opportunities []string `json:"opportunities"`
	Threats       []string `json:"threats"`
}

// BusinessAnalysisResponse is the output from Gemini AI
type BusinessAnalysisResponse struct {
	ProblemSummary       string `json:"problem_summary"`
	TargetMarketAnalysis string `json:"target_market_analysis"`
	SWOT                 SWOT   `json:"swot"`
	MonetizationStrategy string `json:"monetization_strategy"`
	RiskAnalysis         string `json:"risk_analysis"`
	FeasibilityScore     int    `json:"feasibility_score"`
	ExecutiveSummary     string `json:"executive_summary"`
}

// AnalysisResult stores the AI analysis in the database
type AnalysisResult struct {
	ID             int                      `json:"id"`
	IdeaID         int                      `json:"idea_id"`
	FeasibilityScore int                    `json:"feasibility_score"`
	RawAIResponse  BusinessAnalysisResponse `json:"raw_ai_response"`
	CreatedAt      time.Time                `json:"created_at"`
}

// ApiResponse is a standard API response wrapper
type ApiResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse is a standard error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}
