package main

import (
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "voiceline-demo/docs"
	"voiceline-demo/internal/config"
	"voiceline-demo/internal/deepgram"
	"voiceline-demo/internal/deepseek"
	"voiceline-demo/internal/note"
)

// @title         Voiceline Demo API
// @version       1.0
// @description   Voice note ingestion pipeline — transcribe with Deepgram, extract structured notes via DeepSeek, and push to webhook.
// @host          localhost:9090
// @BasePath      /
func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	dg := deepgram.New(cfg.DeepgramKey, cfg.DeepgramLang)
	ds := deepseek.New(cfg.DeepSeekKey)
	svc := note.NewService(dg, ds, cfg.WebhookURL)

	router := gin.Default()
	router.MaxMultipartMemory = 8 << 20 // 8 MiB

	router.POST("/api/v1/voice-note", note.HandleVoiceNote(svc))
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	slog.Info("server starting", "port", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
