package deepgram_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"voiceline-demo/internal/deepgram"
)

func TestTranscribe(t *testing.T) {
	if os.Getenv("DEEPGRAM_API_KEY") == "" {
		t.Skip("DEEPGRAM_API_KEY not set")
	}

	tests := []struct {
		name    string
		lang    string
		file    string
		wantErr bool
	}{
		{
			name: "german audio returns transcript",
			lang: "de",
			file: "testdata/fox_siemens_update.mp3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := deepgram.New(os.Getenv("DEEPGRAM_API_KEY"), tt.lang)

			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()

			transcript, err := client.Transcribe(ctx, filepath.Join(tt.file))
			if err != nil {
				t.Fatalf("Transcribe failed: %v", err)
			}
			if transcript == "" {
				t.Fatal("expected non-empty transcript")
			}
			t.Logf("transcript (%d chars): %q", len(transcript), transcript)
		})
	}
}
