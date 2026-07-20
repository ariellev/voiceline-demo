package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func TestMain(m *testing.M) {
	_ = godotenv.Load()
	os.Exit(m.Run())
}

func TestUploadReceivesFile(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := Config{
		Port:             "9090",
		DeepSeekKey:      os.Getenv("DEEPSEEK_API_KEY"),
		DeepgramKey:      os.Getenv("DEEPGRAM_API_KEY"),
		DeepgramLanguage: "de",
	}

	router := gin.Default()
	router.POST("/api/v1/voice-note", handleVoiceNoteUpload(cfg))

	audioPath := filepath.Join("testdata", "fox_siemens_update.mp3")
	audioData, err := os.ReadFile(audioPath)
	if err != nil {
		t.Fatalf("failed to read test audio file: %v", err)
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("audio", filepath.Base(audioPath))
	if err != nil {
		t.Fatalf("failed to create form file: %v", err)
	}
	if _, err := io.Copy(part, bytes.NewReader(audioData)); err != nil {
		t.Fatalf("failed to copy audio data: %v", err)
	}
	writer.Close()

	req, err := http.NewRequest("POST", "/api/v1/voice-note", &buf)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code == http.StatusBadRequest {
		t.Fatalf("expected file upload to be accepted, got 400: %s", rec.Body.String())
	}

	t.Logf("status: %d — request reached pipeline (file parsed successfully)", rec.Code)
}

func TestTranscribeAudio(t *testing.T) {
	if os.Getenv("DEEPGRAM_API_KEY") == "" {
		t.Skip("DEEPGRAM_API_KEY not set")
	}

	cfg := Config{
		DeepgramKey:      os.Getenv("DEEPGRAM_API_KEY"),
		DeepgramLanguage: "de",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	audioPath := filepath.Join("testdata", "fox_siemens_update.mp3")
	transcript, err := transcribeAudio(ctx, cfg, audioPath)
	if err != nil {
		t.Fatalf("transcribeAudio failed: %v", err)
	}

	if transcript == "" {
		t.Fatal("expected non-empty transcript")
	}

	t.Logf("transcript (%d chars): %q", len(transcript), transcript)
}

func TestExtractNotes(t *testing.T) {
	if os.Getenv("DEEPSEEK_API_KEY") == "" {
		t.Skip("DEEPSEEK_API_KEY not set")
	}

	cfg := Config{
		DeepSeekKey: os.Getenv("DEEPSEEK_API_KEY"),
	}

	transcriptData, err := os.ReadFile(filepath.Join("testdata", "fox_siemens_update.txt"))
	if err != nil {
		t.Fatalf("failed to read transcript fixture: %v", err)
	}
	transcript := string(transcriptData)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	notes, err := extractNotes(ctx, cfg, transcript)
	if err != nil {
		t.Fatalf("extractNotes failed: %v", err)
	}

	if notes.ClientName == "" {
		t.Error("expected client_name to be extracted")
	}
	if notes.Summary == "" {
		t.Error("expected summary to be extracted")
	}
	if len(notes.ActionItems) == 0 {
		t.Error("expected at least one action_item")
	}

	t.Logf("notes: client_name=%q deal_size=%q summary=%q action_items=%q",
		notes.ClientName, notes.DealSize, notes.Summary, notes.ActionItems)
}

func TestEndToEnd(t *testing.T) {
	if os.Getenv("DEEPGRAM_API_KEY") == "" {
		t.Skip("DEEPGRAM_API_KEY not set")
	}
	if os.Getenv("DEEPSEEK_API_KEY") == "" {
		t.Skip("DEEPSEEK_API_KEY not set")
	}

	gin.SetMode(gin.TestMode)

	cfg := Config{
		DeepSeekKey:      os.Getenv("DEEPSEEK_API_KEY"),
		DeepgramKey:      os.Getenv("DEEPGRAM_API_KEY"),
		DeepgramLanguage: "de",
	}

	router := gin.Default()
	router.POST("/api/v1/voice-note", handleVoiceNoteUpload(cfg))

	audioPath := filepath.Join("testdata", "fox_siemens_update.mp3")
	audioData, err := os.ReadFile(audioPath)
	if err != nil {
		t.Fatalf("failed to read test audio file: %v", err)
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("audio", filepath.Base(audioPath))
	if err != nil {
		t.Fatalf("failed to create form file: %v", err)
	}
	if _, err := io.Copy(part, bytes.NewReader(audioData)); err != nil {
		t.Fatalf("failed to copy audio data: %v", err)
	}
	writer.Close()

	req, err := http.NewRequest("POST", "/api/v1/voice-note", &buf)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp VoiceNoteResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "success" {
		t.Errorf("expected status success, got %q", resp.Status)
	}
	if resp.RawTranscript == "" {
		t.Error("expected non-empty raw_transcript")
	}
	if resp.Data.ClientName == "" {
		t.Error("expected data.client_name to be extracted")
	}
	if resp.Data.Summary == "" {
		t.Error("expected data.summary to be extracted")
	}
	if len(resp.Data.ActionItems) == 0 {
		t.Error("expected at least one data.action_items")
	}

	t.Logf("e2e pass: client=%q summary=%q actions=%d",
		resp.Data.ClientName, resp.Data.Summary, len(resp.Data.ActionItems))
}
