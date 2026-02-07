# Development Guide

This guide explains the architecture, code structure, and how to extend the AI Business Idea Validator.

## Architecture Overview

### Layered Architecture

The backend follows a clean, layered architecture:

```
HTTP Request
    ↓
[Router] - Route handling and middleware
    ↓
[Handler] - HTTP request/response parsing
    ↓
[Service] - Business logic and orchestration
    ↓
[Repository] - Data access layer
    ↓
[Database] - PostgreSQL
```

### Component Responsibilities

#### Handler Layer (`internal/handler/handler.go`)
- Accepts HTTP requests
- Validates input data
- Calls service methods
- Returns HTTP responses
- Handles HTTP status codes

#### Service Layer (`internal/service/service.go`)
- Orchestrates business logic
- Calls repositories for data access
- Calls AI client for analysis generation
- Coordinates between multiple repositories
- Contains domain logic

#### Repository Layer (`internal/repository/repository.go`)
- Handles all database operations
- Executes SQL queries
- Transforms database records to domain objects
- No business logic
- No HTTP logic

#### AI Layer (`internal/ai/gemini.go`)
- Wraps Gemini API interactions
- Implements retry logic
- Handles JSON parsing
- Validates responses
- Manages API errors

#### Models (`model/models.go`)
- Data structures for database entities
- Request/response DTOs
- Zero business logic

---

## Code Walkthrough

### Adding a New API Endpoint

Let's say we want to add `DELETE /api/ideas/{id}` to delete an idea.

**Step 1: Add to Handler** (`internal/handler/handler.go`)

```go
// DeleteIdea handles DELETE /api/ideas/:id
func (h *IdeaHandler) DeleteIdea(c *fiber.Ctx) error {
    idStr := c.Params("id")
    ideaID, err := strconv.Atoi(idStr)
    if err != nil {
        return c.Status(http.StatusBadRequest).JSON(model.ErrorResponse{
            Success: false,
            Error:   "Invalid idea ID",
        })
    }

    if err := h.service.DeleteIdea(ideaID); err != nil {
        return c.Status(http.StatusInternalServerError).JSON(model.ErrorResponse{
            Success: false,
            Error:   "Failed to delete idea",
        })
    }

    return c.Status(http.StatusOK).JSON(model.ApiResponse{
        Success: true,
        Message: "Idea deleted successfully",
    })
}
```

**Step 2: Add to Service** (`internal/service/service.go`)

```go
// DeleteIdea deletes an idea and its analysis
func (s *IdeaService) DeleteIdea(ideaID int) error {
    return s.ideaRepo.DeleteIdea(ideaID)
}
```

**Step 3: Add to Repository** (`internal/repository/repository.go`)

```go
// DeleteIdea deletes an idea from the database
func (r *IdeaRepository) DeleteIdea(id int) error {
    result, err := r.db.Exec(
        `DELETE FROM ideas WHERE id = $1`,
        id,
    )
    if err != nil {
        log.Printf("Error deleting idea: %v", err)
        return err
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return err
    }

    if rowsAffected == 0 {
        return fmt.Errorf("idea not found")
    }

    return nil
}
```

**Step 4: Register Route** (`internal/router/router.go`)

```go
api.Delete("/ideas/:id", ideaHandler.DeleteIdea)
```

---

## Database Queries

### Adding a New Analysis Field

Let's add `implementation_timeline` to the analysis.

**Step 1: Update DatabaseSchema** (`database/schema.sql`)

```sql
ALTER TABLE analysis_results ADD COLUMN implementation_timeline TEXT;
```

**Step 2: Update Model** (`model/models.go`)

```go
type BusinessAnalysisResponse struct {
    // ... existing fields
    ImplementationTimeline string `json:"implementation_timeline"`
}
```

**Step 3: Update Repository** (`internal/repository/repository.go`)

```go
// In CreateAnalysisResult, add:
implementation_timeline,

// In the VALUES clause:
result.RawAIResponse.ImplementationTimeline,

// In GetAnalysisResultByIdeaID, add:
result.RawAIResponse.ImplementationTimeline,
```

**Step 4: Update Gemini Prompt** (`internal/ai/gemini.go`)

```go
"implementation_timeline": "Step-by-step timeline for implementation including major milestones",
```

---

## Testing

### Unit Tests Example

Create `internal/service/service_test.go`:

```go
package service

import (
    "testing"
    "ai-idea-validator/model"
)

func TestAnalyzeIdea(t *testing.T) {
    // TODO: Mock Gemini client and repositories
    // Test that analysis is created correctly
}
```

### API Testing with curl

```bash
# Test analyze endpoint
curl -X POST http://localhost:8080/api/analyze \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Idea",
    "description": "A test business idea",
    "target_market": "Everyone",
    "estimated_budget": 10000
  }'

# Test get ideas
curl http://localhost:8080/api/ideas?user_id=1

# Test health
curl http://localhost:8080/health
```

---

## Error Handling

### Current Strategy

1. **Handler**: Catches panics, validates input, formats responses
2. **Service**: Catches database errors, returns readable messages
3. **Repository**: Logs database errors, propagates to service
4. **AI**: Implements retry logic with exponential backoff

### Best Practices

Always return specific errors:

```go
// Good
if err != nil {
    if err == sql.ErrNoRows {
        return nil // idea not found, not an error
    }
    return fmt.Errorf("failed to fetch idea: %w", err)
}

// Avoid
if err != nil {
    return err // vague, hard to debug
}
```

---

## Performance Optimization

### Database Optimization

Current indexes:
```sql
CREATE INDEX idx_ideas_user_id ON ideas(user_id);
CREATE INDEX idx_analysis_idea_id ON analysis_results(idea_id);
```

Future indexes for large-scale apps:
```sql
CREATE INDEX idx_ideas_created_at ON ideas(created_at);
CREATE INDEX idx_analysis_score ON analysis_results(feasibility_score);
```

### Caching (Future Enhancement)

```go
// Add Redis support
type CacheKey struct {
    IdeaID int
}

// Cache analysis results for 1 hour
cache.Set(fmt.Sprintf("analysis:%d", ideaID), analysis, 1*time.Hour)
```

### Connection Pooling

Already configured in `pkg/database/database.go`:

```go
DB.SetMaxOpenConns(25)
DB.SetMaxIdleConns(5)
DB.SetConnMaxLifetime(5 * time.Minute)
```

---

## Frontend Architecture

### State Management

App uses simple state with variables:
- `currentAnalysisData`: Store analysis while displaying
- DOM state for UI (active tabs, hidden elements)

### API Communication

All API calls go through:
```javascript
const API_BASE_URL = 'http://localhost:8080/api';

fetch(`${API_BASE_URL}/endpoint`)
```

### Event Handling

Event delegation with `addEventListener`:
- Tab navigation
- Form submission
- Modal close
- Detail view loading

---

## Configuration Management

### Environment Variables

Backend uses environment-based configuration:

```go
// Load from environment
geminiKey := os.Getenv("GEMINI_API_KEY")
if geminiKey == "" {
    log.Fatal("GEMINI_API_KEY is required")
}
```

### .env File

Example `backend/.env`:
```env
GEMINI_API_KEY=sk_xxx...
DB_HOST=localhost
DB_PORT=5432
```

Never commit `.env` files (use `.env.example`)!

---

## Extending for Production

### Add Authentication

```go
// Add JWT middleware
import "github.com/golang-jwt/jwt/v5"

func JWTMiddleware(c *fiber.Ctx) error {
    token := c.Get("Authorization")
    // Validate token
    return c.Next()
}

// Use in router
api.Use(JWTMiddleware)
```

### Add Rate Limiting

```go
import "github.com/gofiber/fiber/v2/middleware/limiter"

app.Use(limiter.New(limiter.Config{
    Max:        100,
    Expiration: 1 * time.Minute,
}))
```

### Add Logging

```go
import "log/slog"

slog.Info("Idea analyzed", 
    slog.Int("idea_id", ideaID),
    slog.Int("score", score),
)
```

---

## Deployment

### Docker Build

```bash
cd backend
docker build -t ai-validator:latest .
docker run -e GEMINI_API_KEY=xxx ai-validator:latest
```

### Environment Variables for Production

```env
ENV=production
DB_HOST=db.example.com
DB_PORT=5432
DB_USER=prod_user
DB_PASSWORD=secure_password
GEMINI_API_KEY=xxxxx
SERVER_PORT=8080
```

### Health Check

```bash
curl http://localhost:8080/health
# Response: {"status":"ok","message":"API is running"}
```

---

## Common Tasks

### Debugging

```go
// Print variables
log.Printf("Debug: idea=%+v score=%d", idea, score)

// Use debugger
import "github.com/cosmtrek/air" // Live reload
```

### Database Inspection

```bash
docker-compose exec db psql -U postgres -d ai_validator

# View ideas
SELECT * FROM ideas;

# View analysis results
SELECT id, idea_id, feasibility_score FROM analysis_results;

# View specific analysis
SELECT raw_ai_response FROM analysis_results WHERE idea_id = 1 \gx
```

### View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f backend
docker-compose logs -f db
```

---

## Standards & Best Practices

### Go Code Style

- Use `gofmt` for formatting: `go fmt ./...`
- Use `golint` for linting: `go vet ./...`
- Error handling: Always check and wrap errors
- Comments: Exported functions need documentation

### SQL Best Practices

- Always use parameterized queries: `$1, $2` (never string concatenation)
- Proper indexing on frequently queried columns
- Meaningful column names and types

### Frontend Code Style

- Use semantic HTML
- CSS classes follow BEM convention where needed
- Functions have JSDoc comments
- Avoid global variables (use closures)

---

## Resources

- [Fiber Documentation](https://docs.gofiber.io)
- [Google Gemini API](https://ai.google.dev)
- [PostgreSQL Documentation](https://www.postgresql.org/docs)
- [Go Best Practices](https://golang.org/doc/effective_go)

---

**Happy coding! 🚀**
