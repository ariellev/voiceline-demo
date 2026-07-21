package note

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"voiceline-demo/internal/deepseek"
)

type Transcriber interface {
	Transcribe(ctx context.Context, path string) (string, error)
}

type Extractor interface {
	Extract(ctx context.Context, transcript string) (deepseek.MeetingNotes, error)
}

type Service struct {
	transcriber Transcriber
	extractor   Extractor
	webhookURL  string
}

func NewService(tr Transcriber, ex Extractor, webhookURL string) *Service {
	return &Service{
		transcriber: tr,
		extractor:   ex,
		webhookURL:  webhookURL,
	}
}

func (s *Service) Process(ctx context.Context, filePath string) (ProcessResult, error) {
	transcript, err := s.transcriber.Transcribe(ctx, filePath)
	if err != nil {
		return ProcessResult{}, fmt.Errorf("pipeline: %w", err)
	}

	notes, err := s.extractor.Extract(ctx, transcript)
	if err != nil {
		return ProcessResult{}, fmt.Errorf("pipeline: %w", err)
	}

	if s.webhookURL != "" {
		pushWebhook(ctx, s.webhookURL, notes)
	}

	return ProcessResult{
		Transcript:   transcript,
		MeetingNotes: notes,
	}, nil
}

func pushWebhook(ctx context.Context, url string, notes deepseek.MeetingNotes) {
	go func() {
		payload, err := json.Marshal(notes)
		if err != nil {
			slog.Error("webhook marshal", "error", err)
			return
		}

		durCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(durCtx, http.MethodPost, url, bytes.NewReader(payload))
		if err != nil {
			slog.Error("webhook request", "error", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			slog.Error("webhook call", "error", err)
			return
		}
		resp.Body.Close()
		slog.Info("webhook delivered", "url", url, "status", resp.Status)
	}()
}
