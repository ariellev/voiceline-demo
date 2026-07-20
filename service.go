package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	clientinterfaces "github.com/deepgram/deepgram-go-sdk/pkg/client/interfaces/v1"
	listenrestv1 "github.com/deepgram/deepgram-go-sdk/pkg/client/listen/v1/rest"
	listeninterfaces "github.com/deepgram/deepgram-go-sdk/pkg/api/listen/v1/rest/interfaces"
)

func transcribeAudio(ctx context.Context, cfg Config, filePath string) (string, error) {
	if cfg.DeepgramKey == "" {
		return "", fmt.Errorf("deepgram transcription: DEEPGRAM_API_KEY not set")
	}
	dgClient := listenrestv1.New(cfg.DeepgramKey, &clientinterfaces.ClientOptions{})
	if dgClient == nil {
		return "", fmt.Errorf("deepgram transcription: failed to create client (invalid API key or options)")
	}
	// nova-3 auto-detects language; Language hint improves accuracy for non-English audio.
	dgOptions := &clientinterfaces.PreRecordedTranscriptionOptions{
		Model:       "nova-3",
		Punctuate:   true,
		SmartFormat: true,
		Language:    cfg.DeepgramLanguage,
	}

	var dgResp listeninterfaces.PreRecordedResponse
	err := dgClient.DoFile(ctx, filePath, dgOptions, &dgResp)
	if err != nil {
		return "", fmt.Errorf("deepgram transcription: %w", err)
	}

	alt := dgResp.Results.Channels[0].Alternatives[0]
	return alt.Transcript, nil
}

func extractionSchema() string {
	s := ExtractedMeetingNotes{
		ClientName:  "<client name>",
		DealSize:    "<deal size with currency, or empty>",
		Summary:     "<1-2 sentence summary>",
		ActionItems: []string{"<action item 1>", "<action item 2>"},
	}
	b, _ := json.Marshal(s)
	return string(b)
}

func extractNotes(ctx context.Context, cfg Config, transcript string) (ExtractedMeetingNotes, error) {
	systemPrompt := `You are a sales intelligence assistant for a field sales team. Your job is to extract structured meeting notes from raw voice transcripts recorded by sales reps after client meetings. The transcripts may be in German or English.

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
` + extractionSchema()

	payload := map[string]any{
		"model": "deepseek-chat",
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": transcript},
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.deepseek.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return ExtractedMeetingNotes{}, fmt.Errorf("deepseek extraction: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.DeepSeekKey)

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return ExtractedMeetingNotes{}, fmt.Errorf("deepseek extraction: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return ExtractedMeetingNotes{}, fmt.Errorf("deepseek extraction: failed to read response: %w", err)
	}
	if resp.StatusCode != 200 {
		return ExtractedMeetingNotes{}, fmt.Errorf("deepseek extraction: %s — %s", resp.Status, string(respBody))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return ExtractedMeetingNotes{}, fmt.Errorf("deepseek extraction: failed to decode response: %w", err)
	}
	if len(result.Choices) == 0 {
		return ExtractedMeetingNotes{}, fmt.Errorf("deepseek extraction: no choices in response")
	}

	var notes ExtractedMeetingNotes
	_ = json.Unmarshal([]byte(result.Choices[0].Message.Content), &notes)
	return notes, nil
}

func pushToWebhook(url string, data ExtractedMeetingNotes) {
	payloadBytes, _ := json.Marshal(data)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(payloadBytes))
	if err != nil {
		log.Printf("Webhook post error: %v", err)
		return
	}
	defer resp.Body.Close()
	log.Printf("Successfully pushed meeting notes to webhook! Status: %s", resp.Status)
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
