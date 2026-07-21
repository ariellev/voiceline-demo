package note_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"voiceline-demo/internal/deepgram"
	"voiceline-demo/internal/deepseek"
	"voiceline-demo/internal/note"
)

func TestHandleVoiceNoteUpload(t *testing.T) {
	if os.Getenv("DEEPGRAM_API_KEY") == "" || os.Getenv("DEEPSEEK_API_KEY") == "" {
		t.Skip("DEEPGRAM_API_KEY and DEEPSEEK_API_KEY required")
	}

	tests := []struct {
		name       string
		audioFile  string
		wantStatus int
	}{
		{
			name:       "german audio returns structured notes",
			audioFile:  "testdata/fox_siemens_update.mp3",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dg := deepgram.New(os.Getenv("DEEPGRAM_API_KEY"), "de")
			ds := deepseek.New(os.Getenv("DEEPSEEK_API_KEY"))
			svc := note.NewService(dg, ds, "")

			gin.SetMode(gin.TestMode)
			router := gin.New()
			router.POST("/api/v1/voice-note", note.HandleVoiceNote(svc))

			audioData, err := os.ReadFile(filepath.Join(tt.audioFile))
			if err != nil {
				t.Fatalf("read audio: %v", err)
			}

			var buf bytes.Buffer
			w := multipart.NewWriter(&buf)
			part, err := w.CreateFormFile("audio", filepath.Base(tt.audioFile))
			if err != nil {
				t.Fatalf("create form file: %v", err)
			}
			if _, err := io.Copy(part, bytes.NewReader(audioData)); err != nil {
				t.Fatalf("copy audio: %v", err)
			}
			w.Close()

			req := httptest.NewRequest(http.MethodPost, "/api/v1/voice-note", &buf)
			req.Header.Set("Content-Type", w.FormDataContentType())
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}

			var resp note.VoiceNoteResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if resp.Status != "success" {
				t.Errorf("expected status success, got %q", resp.Status)
			}
			if resp.RawTranscript == "" {
				t.Error("expected non-empty raw_transcript")
			}
			if resp.Data.ClientName == "" {
				t.Error("expected non-empty client_name")
			}
			if resp.Data.Summary == "" {
				t.Error("expected non-empty summary")
			}
			if len(resp.Data.ActionItems) == 0 {
				t.Error("expected non-empty action_items")
			}

			t.Logf("client=%q summary=%q actions=%d",
				resp.Data.ClientName, resp.Data.Summary, len(resp.Data.ActionItems))
		})
	}
}
