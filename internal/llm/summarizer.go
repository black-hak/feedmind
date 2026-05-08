package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/black-hak/feedmind/internal/feeds"
)

type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaResponse struct {
	Response string `json:"response"`
}

// Summarize takes a list of feed items and returns an AI-generated briefing.
// It uses the LLM_PROMPT from .env to control what the model focuses on.
func Summarize(items []feeds.Item) (string, error) {
	if len(items) == 0 {
		return "No new items to summarize for today.", nil
	}

	// Build the content block for the LLM
	var sb strings.Builder
	for _, item := range items {
		fmt.Fprintf(&sb, "- Title: %s\n  Link: %s\n  Source: %s\n\n",
			item.Title, item.Link, item.Source)
	}

	promptTemplate := os.Getenv("LLM_PROMPT")
	if promptTemplate == "" {
		promptTemplate = "Summarize the following feed items into a concise daily briefing. Highlight what is most important."
	}

	fullPrompt := promptTemplate + "\n\nFeed items:\n" + sb.String()

	reqBody := ollamaRequest{
		Model:  os.Getenv("LLM_MODEL"),
		Prompt: fullPrompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal LLM request: %w", err)
	}

	baseURL := os.Getenv("LLM_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	resp, err := http.Post(baseURL+"/api/generate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("LLM request failed: %w", err)
	}
	defer resp.Body.Close()

	var ollamaResp ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("failed to decode LLM response: %w", err)
	}

	return ollamaResp.Response, nil
}
