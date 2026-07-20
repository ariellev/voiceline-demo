package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

// handleVoiceNoteUpload godoc
// @Summary      Ingest a voice note
// @Description  Accept an audio file, transcribe with Deepgram and extract structured notes via DeepSeek.
// @Accept       multipart/form-data
// @Produce      json
// @Param        audio formData file true "Audio file to transcribe"
// @Success      200  {object}  VoiceNoteResponse
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/v1/voice-note [post]
func handleVoiceNoteUpload(cfg Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		fileHeader, err := c.FormFile("audio")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "audio file form parameter required"})
			return
		}

		file, err := fileHeader.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
			return
		}
		defer file.Close()

		tempFile, err := os.CreateTemp("", "upload-*.mp3")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create temp file"})
			return
		}
		defer os.Remove(tempFile.Name())
		defer tempFile.Close()

		if _, err := io.Copy(tempFile, file); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save audio chunk"})
			return
		}

		dgCtx, dgCancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
		defer dgCancel()

		transcript, err := transcribeAudio(dgCtx, cfg, tempFile.Name())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		notes, err := extractNotes(c.Request.Context(), cfg, transcript)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if cfg.SheetWebhookURL != "" {
			go pushToWebhook(cfg.SheetWebhookURL, notes)
		}

		c.JSON(http.StatusOK, VoiceNoteResponse{
			Status:        "success",
			RawTranscript: transcript,
			Data:          notes,
		})
	}
}
