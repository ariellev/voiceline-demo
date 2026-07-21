package note

import "voiceline-demo/internal/deepseek"

type VoiceNoteResponse struct {
	Status        string              `json:"status"`
	RawTranscript string              `json:"raw_transcript"`
	Data          deepseek.MeetingNotes `json:"data"`
}

type ProcessResult struct {
	Transcript   string
	MeetingNotes deepseek.MeetingNotes
}
