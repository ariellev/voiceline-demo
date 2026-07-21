package deepseek

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type MeetingNotes struct {
	ClientName  string   `json:"client_name"`
	DealSize    string   `json:"deal_size"`
	Summary     string   `json:"summary"`
	ActionItems []string `json:"action_items"`
}

const schema = `{"client_name":"<client name>","deal_size":"<deal size or empty>","summary":"<1-2 sentence summary>","action_items":["<action item 1>","<action item 2>"]}`

var systemPrompt = `You are a sales intelligence assistant for a field sales team. Your job is to extract structured meeting notes from raw voice transcripts recorded by sales reps after client meetings. The transcripts may be in German or English.

From the transcript, identify and extract these fields:

1. client_name — The name of the client or company the rep met with. Use the full legal name if discernible, otherwise the name as mentioned.
2. deal_size — The monetary value of the deal discussed. Include the amount and currency. If no exact figure is given, use an estimate based on context (e.g., "~$50k", "mid-six-figures"). If none, leave empty.
3. summary — A concise 1-2 sentence summary of the key discussion points, outcomes, and sentiment of the meeting. Write this in the same language as the transcript.
4. action_items — A list of concrete next steps or follow-ups mentioned. Each item should be a specific, actionable task. Write these in the same language as the transcript. If none mentioned, return an empty list.

Rules:
- Respond ONLY in valid JSON matching the schema below.
- If a field cannot be determined from the transcript, leave it as an empty string (or empty array for action_items).
- Do not add any text outside the JSON object.

Schema:
` + schema

type Client struct {
	apiKey string
	http   *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Extract(ctx context.Context, transcript string) (MeetingNotes, error) {
	if c.apiKey == "" {
		return MeetingNotes{}, fmt.Errorf("deepseek: API key not set")
	}

	payload := map[string]any{
		"model": "deepseek-chat",
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": transcript},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return MeetingNotes{}, fmt.Errorf("deepseek: marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.deepseek.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return MeetingNotes{}, fmt.Errorf("deepseek: request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return MeetingNotes{}, fmt.Errorf("deepseek: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return MeetingNotes{}, fmt.Errorf("deepseek: read: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return MeetingNotes{}, fmt.Errorf("deepseek: %s — %s", resp.Status, string(respBody))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return MeetingNotes{}, fmt.Errorf("deepseek: decode: %w", err)
	}
	if len(result.Choices) == 0 {
		return MeetingNotes{}, fmt.Errorf("deepseek: no choices")
	}

	var notes MeetingNotes
	if err := json.Unmarshal([]byte(result.Choices[0].Message.Content), &notes); err != nil {
		return MeetingNotes{}, fmt.Errorf("deepseek: parse notes: %w", err)
	}
	return notes, nil
}
