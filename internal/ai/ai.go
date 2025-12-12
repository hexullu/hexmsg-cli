package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const (
	geminiAPIBaseURL = "https://generativelanguage.googleapis.com/v1"
	geminiModel      = "gemini-2.5-flash"
)

// Provider defines the interface for AI providers
type Provider interface {
	GenerateCommitMessage(diff string) (string, error)
}

// GoogleAIProvider implements the Provider interface for Google AI
type GoogleAIProvider struct {
	APIKey string
	Model  string
}

// NewGoogleAIProvider creates a new Google AI provider
func NewGoogleAIProvider(apiKey string) *GoogleAIProvider {
	return &GoogleAIProvider{
		APIKey: apiKey,
		Model:  geminiModel,
	}
}

// GeminiRequest represents the request structure for Gemini API
type GeminiRequest struct {
	Contents []Content `json:"contents"`
}

// Content represents a content item in the request
type Content struct {
	Parts []Part `json:"parts"`
}

// Part represents a part of content
type Part struct {
	Text string `json:"text"`
}

// GeminiResponse represents the response structure from Gemini API
type GeminiResponse struct {
	Candidates []Candidate `json:"candidates"`
}

// Candidate represents a candidate response
type Candidate struct {
	Content Content `json:"content"`
}

// GenerateCommitMessage generates a commit message using Google AI
func (g *GoogleAIProvider) GenerateCommitMessage(prompt string) (string, error) {
	return g.generateText(prompt)
}

// generateText sends a request to Gemini API and returns the generated text
func (g *GoogleAIProvider) generateText(prompt string) (string, error) {
	// Build the API URL
	model := g.Model
	if model == "" {
		model = geminiModel
	}
	apiURL := fmt.Sprintf("%s/models/%s:generateContent", geminiAPIBaseURL, model)
	
	// Add API key as query parameter
	u, err := url.Parse(apiURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse URL: %w", err)
	}
	q := u.Query()
	q.Set("key", g.APIKey)
	u.RawQuery = q.Encode()

	// Prepare request body
	reqBody := GeminiRequest{
		Contents: []Content{
			{
				Parts: []Part{
					{
						Text: prompt,
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", u.String(), bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		// Try to parse error message for better user experience
		var errorResp struct {
			Error struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Status  string `json:"status"`
			} `json:"error"`
		}
		if err := json.Unmarshal(body, &errorResp); err == nil {
			return "", fmt.Errorf("API error (%d): %s", errorResp.Error.Code, errorResp.Error.Message)
		}
		return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var geminiResp GeminiResponse
	if err := json.Unmarshal(body, &geminiResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Extract text from response
	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no candidates in response")
	}

	return geminiResp.Candidates[0].Content.Parts[0].Text, nil
}
