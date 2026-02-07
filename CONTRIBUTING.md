# Contributing Guide

Thank you for your interest in contributing to the AI Business Idea Validator! This guide will help you get started.

## Code of Conduct

- Be respectful and inclusive
- Focus on the code, not the person
- Help others learn and improve
- Report issues professionally

## Getting Started

### 1. Fork and Clone
```bash
git clone https://github.com/yourusername/ai-idea-validator.git
cd "AI Idea Validator"
```

### 2. Create a Branch
```bash
git checkout -b feature/your-feature-name
# or
git checkout -b fix/bug-description
```

### 3. Set Up Development Environment
```bash
# Backend
cd backend
cp .env.example .env
# Add your GEMINI_API_KEY

# Start everything
cd ..
docker-compose up --build
```

## Development Workflow

### Before You Code

1. Check existing issues and PRs
2. Create an issue for your feature/bug
3. Plan your changes
4. Discuss major changes in the issue

### While You Code

1. **Follow Code Style**
   ```bash
   # Format Go code
   go fmt ./...
   
   # Lint Go code
   go vet ./...
   ```

2. **Write Clear Commits**
   ```bash
   git commit -m "feat: add user authentication"
   git commit -m "fix: resolve database timeout issue"
   git commit -m "docs: update API documentation"
   ```

3. **Test Your Changes**
   ```bash
   # Test backend
   cd backend
   go test ./...
   
   # Test API manually
   curl -X POST http://localhost:8080/api/analyze ...
   ```

4. **Update Documentation**
   - Update README.md if you change features
   - Add code comments for complex logic
   - Update DEVELOPMENT.md for architecture changes
   - Add examples if adding new endpoints

### Commit Message Format

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Type**: feat, fix, docs, style, refactor, test, chore
**Scope**: backend, frontend, database, deployment, etc.
**Subject**: Imperative, present tense, lowercase

**Example:**
```
feat(backend): add rate limiting middleware

Add rate limiting to prevent API abuse.
Uses gofiber/limiter with 100 requests per minute.

Closes #123
```

## Areas for Contribution

### Backend (Go)
- [ ] Add authentication (JWT)
- [ ] Add caching layer (Redis)
- [ ] Improve error handling
- [ ] Add comprehensive logging
- [ ] Write unit tests
- [ ] Add integration tests
- [ ] Performance optimization
- [ ] Add input sanitization

### Frontend (JavaScript)
- [ ] Add more UI features
- [ ] Improve responsive design
- [ ] Add dark mode
- [ ] Enhance accessibility
- [ ] Add loading animations
- [ ] Improve error messages
- [ ] Add keyboard shortcuts
- [ ] Add offline support

### Database
- [ ] Add migrations system
- [ ] Optimize queries
- [ ] Add backup automation
- [ ] Improve indexing
- [ ] Add data validation rules

### Documentation
- [ ] Add API examples
- [ ] Create video tutorials
- [ ] Improve error explanations
- [ ] Add architecture diagrams
- [ ] Translate to other languages
- [ ] Add FAQ section
- [ ] Create deployment guides

### DevOps
- [ ] Add GitHub Actions CI/CD
- [ ] Create Kubernetes configs
- [ ] Add monitoring/alerting
- [ ] Create backup scripts
- [ ] Add terraform configs
- [ ] Improve Docker setup

## Making a Pull Request

### Before Submitting

1. **Pull Latest Changes**
   ```bash
   git fetch origin
   git rebase origin/main
   ```

2. **Test Everything**
   ```bash
   docker-compose down && docker-compose up --build
   # Test all features manually
   ```

3. **Update CHANGELOG** (if exists)

4. **Check for Conflicts**

### PR Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Related Issues
Fixes #123

## Testing
Describe how you tested changes

## Checklist
- [ ] Code follows style guidelines
- [ ] Comments added for complex logic
- [ ] Documentation updated
- [ ] Tests added/updated
- [ ] No new warnings generated
- [ ] Tested on multiple browsers (if frontend)
```

## Code Review Process

1. **Automated Checks**
   - Code formatting
   - Linting
   - Tests

2. **Manual Review**
   - Code quality
   - Architecture decisions
   - Documentation clarity

3. **Author Response**
   - Address feedback
   - Make requested changes
   - Comment on suggestions

4. **Approval & Merge**
   - Maintainer approves
   - Main branch is updated

## Testing Guidelines

### Unit Tests
```go
func TestAnalyzeIdea(t *testing.T) {
    // Arrange
    request := &model.BusinessIdeaRequest{
        Title: "Test Idea",
        Description: "Test description",
    }
    
    // Act
    result, err := service.AnalyzeIdea(ctx, request)
    
    // Assert
    if err != nil {
        t.Fatalf("Expected no error, got %v", err)
    }
    if result == nil {
        t.Fatal("Expected result, got nil")
    }
}
```

### Integration Tests
Test API endpoints end-to-end with real database

### Manual Testing
```bash
# Test form submission
1. Open http://localhost:3000
2. Fill form with test data
3. Submit and verify response
4. Check database

# Test API
curl requests provided in documentation
```

## Documentation Standards

### Code Comments
```go
// AnalyzeIdea processes a business idea through AI analysis
// It creates an idea record, calls the Gemini API, and stores results.
func (s *IdeaService) AnalyzeIdea(ctx context.Context, req *model.BusinessIdeaRequest) (*model.AnalysisResult, error) {
    // Implementation
}
```

### README Updates
- Clear examples
- Proper markdown formatting
- Links to related docs
- Setup instructions accurate

### API Documentation
```markdown
### POST /api/analyze
Analyze a business idea.

**Parameters:**
- title (string, required): Business idea title
- description (string, required): Detailed description

**Response:** 
Returns analysis with feasibility score
```

## Performance Guidelines

### Backend
- Database queries should complete < 100ms
- API responses < 500ms
- Use indexes for frequent queries
- Implement caching for repeated requests

### Frontend
- Page load < 3 seconds
- Smooth 60 FPS animations
- Optimize images
- Minify code for production

## Security Checklist

- [ ] No hardcoded secrets
- [ ] Input validation on all endpoints
- [ ] SQL injection prevention (parameterized queries)
- [ ] XSS protection (HTML escaping)
- [ ] CORS properly configured
- [ ] Rate limiting implemented
- [ ] Error messages don't leak info
- [ ] Authentication if needed

## Reporting Issues

### Bug Report Template
```markdown
## Description
Clear description of the bug

## Steps to Reproduce
1. Open http://localhost:3000
2. Submit idea with [specific data]
3. See [unexpected behavior]

## Expected Behavior
What should happen

## Actual Behavior
What actually happens

## Environment
- OS: Windows/Mac/Linux
- Browser: Chrome/Firefox
- Backend version: commit hash
```

### Feature Request Template
```markdown
## Description
What feature do you want?

## Use Case
Why is this important?

## Implementation Ideas
How could this work?

## Alternative Solutions
Any other approaches?
```

## Development Tools Recommended

### For Go
- GoLand IDE or VS Code with Go extension
- Postman for API testing
- DB Browser for SQLite/PostgreSQL

### For Frontend
- VS Code
- Chrome DevTools
- Live Server extension

### General
- Git GUI (GitHub Desktop, GitKraken)
- Docker Desktop
- Make (or use Makefile commands)

## Common Issues & Solutions

### Issue: Database migration fails
```bash
# Reset database
docker-compose down -v
docker-compose up --build
```

### Issue: Port already in use
```bash
# Identify process
lsof -i :8080

# Kill process
kill -9 <PID>
```

### Issue: API returns 403
```bash
# Check Gemini API key
echo $GEMINI_API_KEY

# Verify in .env
cat backend/.env | grep GEMINI_API_KEY
```

## Learning Resources

### Go
- [Effective Go](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

### Frontend
- [MDN Web Docs](https://developer.mozilla.org/)
- [JavaScript Best Practices](https://google.github.io/styleguide/tsguide.html)

### Database
- [PostgreSQL Tutorial](https://www.postgresql.org/docs/current/tutorial.html)

### Docker
- [Docker Best Practices](https://docs.docker.com/develop/dev-best-practices/)

## Getting Help

1. **Check Documentation**
   - README.md
   - DEVELOPMENT.md
   - Code comments

2. **Search Issues**
   - Someone might have asked before

3. **Ask Questions**
   - Create a discussion
   - Comment on related issue
   - Ask in PR review

4. **Debug Steps**
   - Check logs: `docker-compose logs`
   - Use print statements: `log.Printf()`
   - Test with curl: See examples in docs

## Maintainers

Thanks to the following people who maintain this project:
- [Add your name after contributing!]

## License

By contributing, you agree that your contributions are licensed under the same license as the project (MIT).

## Recognition

Contributors will be recognized in:
- CONTRIBUTORS.md file
- GitHub contributors page
- Project documentation

---

**Thank you for making this project better! 🎉**

Any questions? Create an issue or contact the maintainers.
