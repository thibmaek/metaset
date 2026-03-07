package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"thibmaek/metaset/internal/domain"
)

type Client struct {
	BaseURL string
	APIKey  string
	Model   string
	HTTP    *http.Client
}

func New(baseURL, apiKey, model string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Model:   model,
		HTTP: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

type chatReq struct {
	Model       string      `json:"model"`
	Messages    []chatMsg   `json:"messages"`
	Temperature float64     `json:"temperature"`
	ResponseFmt interface{} `json:"response_format,omitempty"`
}

type chatMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (c *Client) InferFromFilename(filename string) (domain.Metadata, error) {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))

	prompt := fmt.Sprintf(
		"Parse this DJ set filename and return ONLY valid JSON.\n"+
			"Filename: %q\n"+
			"Required JSON fields:\n"+
			"- artist (string)\n"+
			"- title (string)\n"+
			"- year (string or null)\n"+
			"Do not include or suggest genre. No markdown, no explanation, only JSON.",
		base,
	)

	reqBody := chatReq{
		Model: c.Model,
		Messages: []chatMsg{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.2,
	}

	b, err := json.Marshal(reqBody)
	if err != nil {
		return domain.Metadata{}, fmt.Errorf("marshal request: %w", err)
	}
	req, err := http.NewRequest("POST", c.BaseURL+"/v1/chat/completions", bytes.NewReader(b))
	if err != nil {
		return domain.Metadata{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return domain.Metadata{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return domain.Metadata{}, fmt.Errorf("openai api status: %s", resp.Status)
	}

	var out chatResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return domain.Metadata{}, err
	}
	if len(out.Choices) == 0 {
		return domain.Metadata{}, fmt.Errorf("no choices in response")
	}

	content := out.Choices[0].Message.Content
	md, err := parseMetadata(content)
	if err != nil {
		return domain.Metadata{}, err
	}

	// Never use AI-suggested genre; leave empty.
	md.Genre = ""

	return md, nil
}

// WebSuggestion holds title and optional year from a web lookup.
type WebSuggestion struct {
	Title string
	Year  string
}

// SuggestTitleFromWeb asks the model to look up the DJ set online (using web capabilities
// if available) and return title and optional year. Use when filename-based inference is unclear.
func (c *Client) SuggestTitleFromWeb(filename string) (WebSuggestion, error) {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))

	prompt := fmt.Sprintf(
		"The following is a DJ set or mix filename (without extension): %q\n\n"+
			"If you can look up the web (use search/browse if your environment allows), find the actual set title and the year it was released or recorded. "+
			"Respond with ONLY valid JSON, no markdown or explanation. Required fields:\n"+
			"- title (string): the set title\n"+
			"- year (string or null): 4-digit year if found, else null\n"+
			"If you cannot look it up or find nothing, infer the best title from the filename and set year to null.",
		base,
	)

	reqBody := chatReq{
		Model: c.Model,
		Messages: []chatMsg{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.3,
	}

	b, err := json.Marshal(reqBody)
	if err != nil {
		return WebSuggestion{}, fmt.Errorf("marshal request: %w", err)
	}
	req, err := http.NewRequest("POST", c.BaseURL+"/v1/chat/completions", bytes.NewReader(b))
	if err != nil {
		return WebSuggestion{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return WebSuggestion{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return WebSuggestion{}, fmt.Errorf("openai api status: %s", resp.Status)
	}

	var out chatResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return WebSuggestion{}, err
	}
	if len(out.Choices) == 0 {
		return WebSuggestion{}, fmt.Errorf("no choices in response")
	}

	raw := out.Choices[0].Message.Content
	return parseWebSuggestion(raw)
}

// parseWebSuggestion extracts title and year from JSON (with optional markdown fences).
func parseWebSuggestion(raw string) (WebSuggestion, error) {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
		s = strings.TrimSpace(s)
	}
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return WebSuggestion{}, fmt.Errorf("no JSON object in response")
	}
	s = s[start : end+1]

	var tmp struct {
		Title string      `json:"title"`
		Year  interface{} `json:"year"`
	}
	if err := json.Unmarshal([]byte(s), &tmp); err != nil {
		return WebSuggestion{}, err
	}

	out := WebSuggestion{Title: strings.TrimSpace(tmp.Title)}
	switch v := tmp.Year.(type) {
	case string:
		out.Year = domain.NormalizeYear(strings.TrimSpace(v))
	case float64:
		out.Year = domain.NormalizeYear(fmt.Sprintf("%.0f", v))
	case nil:
		// leave empty
	default:
		out.Year = domain.NormalizeYear(fmt.Sprintf("%v", v))
	}
	return out, nil
}

func parseMetadata(raw string) (domain.Metadata, error) {
	s := strings.TrimSpace(raw)

	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
		s = strings.TrimSpace(s)
	}

	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		s = s[start : end+1]
	}

	var tmp struct {
		Artist string      `json:"artist"`
		Title  string      `json:"title"`
		Genre  string      `json:"genre"`
		Year   interface{} `json:"year"`
	}

	if err := json.Unmarshal([]byte(s), &tmp); err != nil {
		return domain.Metadata{}, err
	}

	md := domain.Metadata{
		Artist: strings.TrimSpace(tmp.Artist),
		Title:  strings.TrimSpace(tmp.Title),
		Genre:  strings.TrimSpace(tmp.Genre),
	}

	switch v := tmp.Year.(type) {
	case string:
		md.Year = domain.NormalizeYear(strings.TrimSpace(v))
	case float64:
		md.Year = domain.NormalizeYear(fmt.Sprintf("%.0f", v))
	case nil:
		md.Year = ""
	default:
		md.Year = ""
	}

	return md, nil
}
