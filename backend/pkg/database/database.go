package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/glebarez/go-sqlite"
)

var DB *sql.DB

// ConnectDB initializes database connection (now supporting SQLite)
func ConnectDB(dbURL string) error {
	var err error
	// Use sqlite driver for direct file access
	DB, err = sql.Open("sqlite", "./validator.db")
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	err = DB.Ping()
	if err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connected successfully (using SQLite)")
	return nil
}

// InitTables creates necessary tables
func InitTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ideas (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		target_market TEXT,
		estimated_budget INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS analysis_results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		idea_id INTEGER NOT NULL UNIQUE REFERENCES ideas(id) ON DELETE CASCADE,
		feasibility_score INTEGER NOT NULL CHECK (feasibility_score >= 1 AND feasibility_score <= 10),
		problem_summary TEXT,
		target_market_analysis TEXT,
		swot_strengths TEXT, -- Stored as comma separated or JSON string for SQLite simplicity
		swot_weaknesses TEXT,
		swot_opportunities TEXT,
		swot_threats TEXT,
		monetization_strategy TEXT,
		risk_analysis TEXT,
		executive_summary TEXT,
		raw_ai_response TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_ideas_user_id ON ideas(user_id);
	CREATE INDEX IF NOT EXISTS idx_analysis_idea_id ON analysis_results(idea_id);
	`

	_, err := DB.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	log.Println("Database tables initialized successfully")
	return nil
}

// CloseDB closes database connection
func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
