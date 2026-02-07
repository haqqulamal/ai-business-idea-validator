# 🚀 AI Business Idea Validator (Startup Feasibility Analyzer)

A full-stack application that leverages AI to analyze and validate startup/business ideas. Get comprehensive feasibility reports powered by Google Gemini API.

## 🎯 Features

### Core Functionality
- **Business Idea Submission**: Users can submit ideas with title, description, target market, and estimated budget
- **AI-Powered Analysis**: Get instant feasibility analysis including:
  - Problem Statement Summary
  - Target Market Analysis
  - SWOT Analysis (Strengths, Weaknesses, Opportunities, Threats)
  - Monetization Strategy Suggestions
  - Risk Analysis
  - Feasibility Score (1-10)
  - Executive Summary
- **Idea Dashboard**: View, compare, and manage all analyzed ideas
- **Persistent Storage**: All ideas and analyses stored in PostgreSQL
- **Responsive UI**: Modern, clean SaaS-style interface

### Technical Features
- RESTful API with proper error handling
- Retry logic with exponential backoff for AI requests
- Comprehensive SWOT analysis in 4-column grid layout
- Modal-based detail view
- Loading states and error handling
- Professional logging

## 🏗️ Project Structure

```
AI Idea Validator/
├── backend/
│   ├── cmd/
│   ├── internal/
│   │   ├── ai/
│   │   │   └── gemini.go          # Gemini API integration
│   │   ├── handler/
│   │   │   └── handler.go         # HTTP handlers
│   │   ├── repository/
│   │   │   └── repository.go      # Database operations
│   │   ├── router/
│   │   │   └── router.go          # Route configuration
│   │   └── service/
│   │       └── service.go         # Business logic
│   ├── model/
│   │   └── models.go              # Data models
│   ├── pkg/
│   │   └── database/
│   │       └── database.go        # Database connection & setup
│   ├── main.go                    # Application entry point
│   ├── go.mod                     # Go dependencies
│   ├── Dockerfile                 # Backend Docker image
│   └── .env.example               # Environment variables template
├── frontend/
│   ├── index.html                 # Main HTML
│   ├── app.js                     # Application logic
│   ├── styles.css                 # Styling
├── database/
│   └── schema.sql                 # Database schema
├── docker-compose.yml              # Docker composition
└── README.md                       # This file
```

## 📋 Database Schema

### Users Table
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Ideas Table
```sql
CREATE TABLE ideas (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id),
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    target_market VARCHAR(255),
    estimated_budget INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Analysis Results Table
```sql
CREATE TABLE analysis_results (
    id SERIAL PRIMARY KEY,
    idea_id INTEGER NOT NULL UNIQUE REFERENCES ideas(id),
    feasibility_score INTEGER NOT NULL,
    problem_summary TEXT,
    target_market_analysis TEXT,
    swot_strengths TEXT[],
    swot_weaknesses TEXT[],
    swot_opportunities TEXT[],
    swot_threats TEXT[],
    monetization_strategy TEXT,
    risk_analysis TEXT,
    executive_summary TEXT,
    raw_ai_response JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## 🔌 API Endpoints

### POST /api/analyze
Submit a business idea for analysis.

**Request Body:**
```json
{
  "title": "AI-Powered Meal Planning App",
  "description": "An app that uses AI to create personalized meal plans...",
  "target_market": "Health-conscious professionals aged 25-40",
  "estimated_budget": 50000
}
```

**Response:**
```json
{
  "success": true,
  "message": "Analysis completed successfully",
  "data": {
    "id": 1,
    "idea_id": 1,
    "feasibility_score": 8,
    "raw_ai_response": {
      "problem_summary": "...",
      "target_market_analysis": "...",
      "swot": {...},
      "monetization_strategy": "...",
      "risk_analysis": "...",
      "feasibility_score": 8,
      "executive_summary": "..."
    }
  }
}
```

### GET /api/ideas
Get all ideas for a user.

**Query Parameters:**
- `user_id` (default: 1)

**Response:**
```json
{
  "success": true,
  "message": "Ideas retrieved successfully",
  "data": [
    {
      "id": 1,
      "user_id": 1,
      "title": "AI-Powered Meal Planning App",
      "description": "...",
      "target_market": "...",
      "estimated_budget": 50000,
      "created_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

### GET /api/ideas/{id}
Get a specific idea with its analysis.

**Response:**
```json
{
  "success": true,
  "message": "Idea details retrieved successfully",
  "data": {
    "idea": {...},
    "analysis": {...}
  }
}
```

### GET /api/ideas/{id}/analysis
Get analysis results for an idea.

## 🚀 Getting Started

### Prerequisites
- Docker & Docker Compose (recommended)
- OR
  - Go 1.21+
  - PostgreSQL 15+
  - Node.js 18+ (for frontend)

### Option 1: Docker Compose (Recommended)

1. **Clone and navigate to the project:**
```bash
cd "AI Idea Validator"
```

2. **Set up environment variables:**
```bash
cp backend/.env.example backend/.env
# Edit backend/.env with your Gemini API key
```

3. **Get your Gemini API Key:**
   - Visit [Google AI Studio](https://aistudio.google.com/app/apikey)
   - Create/copy your API key
   - Add it to `backend/.env`: `GEMINI_API_KEY=your_key_here`

4. **Start all services:**
```bash
docker-compose up --build
```

5. **Services will be available at:**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - Database: localhost:5432

### Option 2: Manual Setup

#### Backend Setup
```bash
cd backend

# Install dependencies
go mod download

# Create .env file
cp .env.example .env
# Edit .env and add your GEMINI_API_KEY

# Run the backend
go run main.go
```

#### Database Setup
```bash
# Create PostgreSQL database
createdb ai_validator

# Apply schema
psql ai_validator < database/schema.sql
```

#### Frontend Setup
```bash
cd frontend

# Simply open index.html in browser or use a local server
# Option 1: Python
python -m http.server 3000

# Option 2: Node.js http-server
npx http-server -p 3000
```

### Option 3: Individual Docker Containers

```bash
# Start PostgreSQL
docker run -d \
  --name ai_validator_db \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=ai_validator \
  -p 5432:5432 \
  -v ./database/schema.sql:/docker-entrypoint-initdb.d/schema.sql \
  postgres:15-alpine

# Build and run backend
cd backend
docker build -t ai_validator_backend .
docker run -d \
  --name ai_validator_backend \
  --link ai_validator_db:db \
  -p 8080:8080 \
  -e GEMINI_API_KEY=your_key_here \
  -e DB_HOST=db \
  ai_validator_backend

# Frontend (serve from local directory)
cd frontend
npx http-server -p 3000
```

## 🎨 Frontend Usage

### Submit an Idea
1. Navigate to "Submit Idea" tab
2. Fill in the form with:
   - Business Idea Title (required)
   - Detailed Description (required)
   - Target Market (optional)
   - Estimated Budget (optional)
3. Click "Analyze My Idea"
4. Wait for AI analysis (10-30 seconds)
5. View results with feasibility score and detailed analysis

### View Dashboard
1. Click "Dashboard" tab
2. See all your submitted ideas with scores
3. Click on any idea card to view full analysis
4. Download analysis as JSON if needed

## 🔧 Environment Variables

Create `backend/.env`:

```env
# Gemini API Configuration
GEMINI_API_KEY=your_gemini_api_key_here
GEMINI_MODEL=gemini-1.5-flash

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=ai_validator

# Server Configuration
SERVER_PORT=8080
ENV=development
```

## 📝 Example Analysis Prompt

The system sends this prompt structure to Gemini:

```
You are a professional startup consultant with 20 years of experience. 
Analyze the following business idea and provide a structured feasibility assessment.

Business Idea: {title}
Description: {description}
Target Market: {target_market}
Estimated Budget: ${estimated_budget}

[Returns structured JSON with analysis]
```

## 🛠️ Technology Stack

### Backend
- **Framework**: Fiber (Go web framework)
- **Database**: PostgreSQL
- **AI**: Google Gemini API
- **HTTP Client**: genai (Google's SDK)

### Frontend
- **HTML5** with semantic markup
- **Vanilla JavaScript** (no dependencies)
- **CSS3** with CSS Grid and Flexbox
- **Fetch API** for HTTP requests

### DevOps
- **Docker** for containerization
- **Docker Compose** for orchestration
- **PostgreSQL 15** for database

## 📊 Feasibility Score Interpretation

- **9-10**: 🌟 Excellent - Very promising
- **7-8**: 👍 Good - Viable opportunity
- **5-6**: ⚖️ Fair - Requires refinement
- **3-4**: ⚠️ Challenging - Significant obstacles
- **1-2**: ❌ Not promising - Major concerns

## 🔐 Security Considerations

- API key stored in environment variables (never committed)
- CORS configured for frontend access
- Input validation on form submission and API endpoints
- XSS protection through HTML escaping
- Parameterized database queries prevent SQL injection

## 📈 Performance Features

- **Retry Logic**: 3 attempts with exponential backoff for Gemini API
- **Database Indexes**: On user_id and idea_id for fast queries
- **Lazy Loading**: Ideas loaded on dashboard tab click
- **Efficient UI**: Single-page application with no full page reloads

## 🧪 Testing

### Test the API manually:

```bash
# Create an idea and get analysis
curl -X POST http://localhost:8080/api/analyze \
  -H "Content-Type: application/json" \
  -d '{
    "title": "FinTech App",
    "description": "A mobile app for personal finance management using AI budgeting...",
    "target_market": "Millennials",
    "estimated_budget": 100000
  }'

# Get all ideas
curl http://localhost:8080/api/ideas?user_id=1

# Get idea detail
curl http://localhost:8080/api/ideas/1

# Health check
curl http://localhost:8080/health
```

## 🚨 Troubleshooting

### Database Connection Error
```
Error: failed to connect to database
```
- Ensure PostgreSQL is running
- Check DB_HOST, DB_PORT, DB_USER, DB_PASSWORD in .env
- Verify database name exists

### Gemini API Error
```
Error: failed to generate analysis
```
- Verify GEMINI_API_KEY is set correctly
- Check Gemini API key has access to the correct model
- Ensure rate limits haven't been exceeded

### Frontend Can't Connect to Backend
```
No results showing on submit
```
- Verify backend is running on `http://localhost:8080`
- Check CORS is enabled (should be in production too)
- Open browser console for detailed error messages

### Docker Issues
```
docker-compose: command not found
```
- Install Docker Desktop (includes docker-compose)
- Or use: `docker compose up --build`

## 📚 Additional Resources

- [Fiber Framework Docs](https://docs.gofiber.io/)
- [Google Gemini API Docs](https://ai.google.dev/)
- [PostgreSQL Docs](https://www.postgresql.org/docs/)
- [Docker Docs](https://docs.docker.com/)

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 👨‍💻 Author

AI Business Idea Validator - Full-Stack Project (2024)

---

**Happy validating! 🎉**
