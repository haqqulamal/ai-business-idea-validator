package repository

import (
	"database/sql"
	"encoding/json"
	"log"
	"strings"

	"ai-idea-validator/model"
	"ai-idea-validator/pkg/database"
)

// IdeaRepository handles idea database operations
type IdeaRepository struct {
	db *sql.DB
}

// NewIdeaRepository creates a new idea repository
func NewIdeaRepository() *IdeaRepository {
	return &IdeaRepository{
		db: database.DB,
	}
}

// CreateIdea saves a new business idea (SQLite compatible)
func (r *IdeaRepository) CreateIdea(idea *model.Idea) (int, error) {
	res, err := r.db.Exec(
		`INSERT INTO ideas (user_id, title, description, target_market, estimated_budget)
		 VALUES (?, ?, ?, ?, ?)`,
		idea.UserID, idea.Title, idea.Description, idea.TargetMarket, idea.EstimatedBudget,
	)

	if err != nil {
		log.Printf("Error creating idea: %v", err)
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

// GetIdeaByID retrieves an idea by its ID
func (r *IdeaRepository) GetIdeaByID(id int) (*model.Idea, error) {
	var idea model.Idea
	err := r.db.QueryRow(
		`SELECT id, user_id, title, description, target_market, estimated_budget, created_at
		 FROM ideas WHERE id = ?`,
		id,
	).Scan(
		&idea.ID, &idea.UserID, &idea.Title, &idea.Description,
		&idea.TargetMarket, &idea.EstimatedBudget, &idea.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Printf("Error getting idea: %v", err)
		return nil, err
	}

	return &idea, nil
}

// GetAllIdeas retrieves all ideas for a user
func (r *IdeaRepository) GetAllIdeas(userID int) ([]model.Idea, error) {
	rows, err := r.db.Query(
		`SELECT id, user_id, title, description, target_market, estimated_budget, created_at
		 FROM ideas WHERE user_id = ? ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		log.Printf("Error querying ideas: %v", err)
		return nil, err
	}
	defer rows.Close()

	var ideas []model.Idea
	for rows.Next() {
		var idea model.Idea
		err := rows.Scan(
			&idea.ID, &idea.UserID, &idea.Title, &idea.Description,
			&idea.TargetMarket, &idea.EstimatedBudget, &idea.CreatedAt,
		)
		if err != nil {
			log.Printf("Error scanning idea: %v", err)
			return nil, err
		}
		ideas = append(ideas, idea)
	}

	return ideas, rows.Err()
}

// AnalysisResultRepository handles analysis result database operations
type AnalysisResultRepository struct {
	db *sql.DB
}

// NewAnalysisResultRepository creates a new analysis result repository
func NewAnalysisResultRepository() *AnalysisResultRepository {
	return &AnalysisResultRepository{
		db: database.DB,
	}
}

// CreateAnalysisResult saves an analysis result (SQLite compatible)
func (r *AnalysisResultRepository) CreateAnalysisResult(result *model.AnalysisResult) (int, error) {
	rawJSON, err := json.Marshal(result.RawAIResponse)
	if err != nil {
		log.Printf("Error marshaling JSON: %v", err)
		return 0, err
	}

	swot := result.RawAIResponse.SWOT
	strengths := strings.Join(swot.Strengths, "|")
	weaknesses := strings.Join(swot.Weaknesses, "|")
	opportunities := strings.Join(swot.Opportunities, "|")
	threats := strings.Join(swot.Threats, "|")

	res, err := r.db.Exec(
		`INSERT INTO analysis_results 
		 (idea_id, feasibility_score, problem_summary, target_market_analysis,
		  swot_strengths, swot_weaknesses, swot_opportunities, swot_threats,
		  monetization_strategy, risk_analysis, executive_summary, raw_ai_response)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		result.IdeaID,
		result.FeasibilityScore,
		result.RawAIResponse.ProblemSummary,
		result.RawAIResponse.TargetMarketAnalysis,
		strengths,
		weaknesses,
		opportunities,
		threats,
		result.RawAIResponse.MonetizationStrategy,
		result.RawAIResponse.RiskAnalysis,
		result.RawAIResponse.ExecutiveSummary,
		string(rawJSON),
	)

	if err != nil {
		log.Printf("Error creating analysis result: %v", err)
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

// GetAnalysisResultByIdeaID retrieves analysis result for an idea (SQLite compatible)
func (r *AnalysisResultRepository) GetAnalysisResultByIdeaID(ideaID int) (*model.AnalysisResult, error) {
	var result model.AnalysisResult
	var strengthsRaw, weaknessesRaw, opportunitiesRaw, threatsRaw string
	var rawJSON string

	err := r.db.QueryRow(
		`SELECT id, idea_id, feasibility_score, problem_summary, target_market_analysis,
		         swot_strengths, swot_weaknesses, swot_opportunities, swot_threats,
		         monetization_strategy, risk_analysis, executive_summary, raw_ai_response, created_at
		 FROM analysis_results WHERE idea_id = ?`,
		ideaID,
	).Scan(
		&result.ID, &result.IdeaID, &result.FeasibilityScore,
		&result.RawAIResponse.ProblemSummary,
		&result.RawAIResponse.TargetMarketAnalysis,
		&strengthsRaw, &weaknessesRaw, &opportunitiesRaw, &threatsRaw,
		&result.RawAIResponse.MonetizationStrategy,
		&result.RawAIResponse.RiskAnalysis,
		&result.RawAIResponse.ExecutiveSummary,
		&rawJSON,
		&result.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Printf("Error getting analysis result: %v", err)
		return nil, err
	}

	result.RawAIResponse.SWOT = model.SWOT{
		Strengths:     strings.Split(strengthsRaw, "|"),
		Weaknesses:    strings.Split(weaknessesRaw, "|"),
		Opportunities: strings.Split(opportunitiesRaw, "|"),
		Threats:       strings.Split(threatsRaw, "|"),
	}

	return &result, nil
}

// UserRepository handles user database operations
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository() *UserRepository {
	return &UserRepository{
		db: database.DB,
	}
}

// CreateUser creates a new user (SQLite compatible)
func (r *UserRepository) CreateUser() (int, error) {
	res, err := r.db.Exec(`INSERT INTO users (created_at) VALUES (CURRENT_TIMESTAMP)`)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}
