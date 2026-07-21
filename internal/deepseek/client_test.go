package deepseek_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"voiceline-demo/internal/deepseek"
)

func TestExtract(t *testing.T) {
	if os.Getenv("DEEPSEEK_API_KEY") == "" {
		t.Skip("DEEPSEEK_API_KEY not set")
	}

	tests := []struct {
		name        string
		fixture     string
		wantClient  bool
		wantSummary bool
		wantActions bool
	}{
		{
			name:        "german sales transcript extracts structured notes",
			fixture:     "testdata/fox_siemens_update.txt",
			wantClient:  true,
			wantSummary: true,
			wantActions: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(tt.fixture))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}

			client := deepseek.New(os.Getenv("DEEPSEEK_API_KEY"))
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			notes, err := client.Extract(ctx, string(data))
			if err != nil {
				t.Fatalf("Extract failed: %v", err)
			}

			if tt.wantClient && notes.ClientName == "" {
				t.Error("expected non-empty client_name")
			}
			if tt.wantSummary && notes.Summary == "" {
				t.Error("expected non-empty summary")
			}
			if tt.wantActions && len(notes.ActionItems) == 0 {
				t.Error("expected at least one action_item")
			}
			t.Logf("notes: client=%q summary=%q actions=%d",
				notes.ClientName, notes.Summary, len(notes.ActionItems))
		})
	}
}
