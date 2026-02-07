package ai

import (
"context"
"encoding/json"
"fmt"
"log"
"strings"
"time"

"ai-idea-validator/model"

"google.golang.org/genai"
)

type GeminiClient struct {
client *genai.Client
model  string
}

func NewGeminiClient(apiKey string, modelName string) (*GeminiClient, error) {
ctx := context.Background()
client, err := genai.NewClient(ctx, &genai.ClientConfig{
APIKey: apiKey,
})
if err != nil {
return nil, fmt.Errorf("failed to create Gemini client: %w", err)
}

return &GeminiClient{
client: client,
model:  modelName,
}, nil
}

func (gc *GeminiClient) GenerateBusinessAnalysis(ctx context.Context, req *model.BusinessIdeaRequest) (*model.BusinessAnalysisResponse, error) {
maxRetries := 3
var lastErr error

for attempt := 1; attempt <= maxRetries; attempt++ {
response, err := gc.generateAnalysisAttempt(ctx, req)
if err == nil {
return response, nil
}

lastErr = err
log.Printf("Attempt %d failed: %v", attempt, err)

if attempt < maxRetries {
backoff := time.Duration(attempt) * time.Second
time.Sleep(backoff)
}
}

return nil, fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
}

func (gc *GeminiClient) generateAnalysisAttempt(ctx context.Context, req *model.BusinessIdeaRequest) (*model.BusinessAnalysisResponse, error) {
prompt := gc.buildPrompt(req)

temp := float32(0.7)
tokens := int32(2048)
config := &genai.GenerateContentConfig{
Temperature:      &temp,
MaxOutputTokens:  tokens,
ResponseMIMEType: "application/json",
}

resp, err := gc.client.Models.GenerateContent(ctx, gc.model, genai.Text(prompt), config)
if err != nil {
return nil, fmt.Errorf("failed content: %w", err)
}

if resp == nil || len(resp.Candidates) == 0 {
return nil, fmt.Errorf("no candidates")
}

var responseText string
for _, part := range resp.Candidates[0].Content.Parts {
if part.Text != "" {
responseText += part.Text
}
}

var analysis model.BusinessAnalysisResponse
jsonStr := cleanJSONResponse(responseText)

if err := json.Unmarshal([]byte(jsonStr), &analysis); err != nil {
return nil, fmt.Errorf("parse error: %w", err)
}

return &analysis, nil
}

func cleanJSONResponse(text string) string {
text = strings.TrimSpace(text)
if strings.HasPrefix(text, "```json") {
text = strings.TrimPrefix(text, "```json")
text = strings.TrimSuffix(text, "```")
} else if strings.HasPrefix(text, "```") {
text = strings.TrimPrefix(text, "```")
text = strings.TrimSuffix(text, "```")
}
return strings.TrimSpace(text)
}

func (gc *GeminiClient) buildPrompt(req *model.BusinessIdeaRequest) string {
prompt := `Professional startup consultant analysis for:
Idea: %s
Description: %s`
if req.TargetMarket != "" { prompt += "\nMarket: " + req.TargetMarket }
prompt += "\nOutput JSON format with problem_summary, target_market_analysis, swot (strengths, weaknesses, opportunities, threats), monetization_strategy, risk_analysis, feasibility_score, executive_summary."
return fmt.Sprintf(prompt, req.Title, req.Description)
}

func (gc *GeminiClient) Close() error { return nil }