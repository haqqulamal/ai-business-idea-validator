# Quick Start Guide

## 5-Minute Setup with Docker

### Step 1: Get Gemini API Key (2 minutes)

1. Go to [Google AI Studio](https://aistudio.google.com/app/apikey)
2. Click "Create API Key"
3. Copy the key

### Step 2: Configure Environment (1 minute)

```bash
cd "AI Idea Validator"
cp backend/.env.example backend/.env
```

Then edit `backend/.env` and replace `your_gemini_api_key_here` with your actual key.

### Step 3: Start Everything (2 minutes)

```bash
docker-compose up --build
```

Wait for "listening on :8080" and "listening on :3000" messages.

### Step 4: Open and Use

1. Open http://localhost:3000 in your browser
2. Submit a business idea in the form
3. Wait 10-30 seconds for AI analysis
4. View your complete feasibility report!

---

## Manual Setup (If you don't have Docker)

### Prerequisites
- Go 1.21+ https://golang.org/dl
- PostgreSQL 15+ https://www.postgresql.org/download
- Node.js 18+ https://nodejs.org

### Step 1: Database

```bash
createdb ai_validator
psql ai_validator < database/schema.sql
```

### Step 2: Backend

```bash
cd backend
cp .env.example .env
# Edit .env and add GEMINI_API_KEY

go mod download
go run main.go
```

Backend will start on http://localhost:8080

### Step 3: Frontend

Open another terminal:

```bash
cd frontend
python -m http.server 3000

# OR if you have npx:
npx http-server -p 3000
```

Frontend will start on http://localhost:3000

---

## First Time Testing

Try submitting this idea:

**Title:** 
```
AI-Powered Personal Finance App
```

**Description:**
```
A mobile and web application that uses artificial intelligence and machine learning to help users manage their personal finances, including budgeting, investment recommendations, and automated savings plans based on spending patterns and financial goals.
```

**Target Market:** (optional)
```
Millennials and Gen Z with annual income $30k-$150k
```

**Budget:** (optional)
```
150000
```

Click "Analyze My Idea" and wait!

---

## Troubleshooting

### "Address already in use" error
The port is already taken. Change in `docker-compose.yml`:
- Frontend: change `"3000:3000"` to `"3001:3000"`
- Backend: change `"8080:8080"` to `"8081:8080"`

### "Connection refused" to database
Make sure PostgreSQL is running:
```bash
# macOS with Homebrew
brew services start postgresql

# Ubuntu/Debian
sudo systemctl start postgresql

# Windows
# Start PostgreSQL from Services
```

### Browser shows "Cannot GET /" on frontend
The http-server might not be running. Check terminal for errors.

### API returns 403/401 errors
- Check GEMINI_API_KEY is correct
- Make sure the API key hasn't hit rate limits
- Try creating a new one at https://aistudio.google.com/app/apikey

### Docker container crashes immediately
Check logs:
```bash
docker-compose logs backend
```

Common issues:
- Missing GEMINI_API_KEY in .env
- Port already in use
- Database not ready

---

## Next Steps

1. **Explore Dashboard**: Submit multiple ideas and compare scores
2. **Save Results**: Click "Save This Analysis" to download as JSON
3. **Customize**: Edit styles.css to match your brand
4. **Deploy**: See README.md for production deployment guide

---

## Getting Help

Check the full README.md for:
- API documentation
- Environment variables
- Database schema details
- Advanced configuration
- Production deployment

---

**Questions?** Check the README.md or create an issue!
