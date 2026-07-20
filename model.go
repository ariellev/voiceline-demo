package main

type Config struct {
	Port              string
	DeepSeekKey       string
	DeepgramKey       string
	DeepgramLanguage  string
	SheetWebhookURL   string
}

type ExtractedMeetingNotes struct {
	ClientName  string   `json:"client_name"`
	DealSize    string   `json:"deal_size"`
	Summary     string   `json:"summary"`
	ActionItems []string `json:"action_items"`
}

type VoiceNoteResponse struct {
	Status        string                `json:"status"`
	RawTranscript string                `json:"raw_transcript"`
	Data          ExtractedMeetingNotes `json:"data"`
}
