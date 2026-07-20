package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "voiceline-demo/docs"
)

// @title         Voiceline Demo API
// @version       1.0
// @description   Voice note ingestion pipeline — transcribe with Deepgram, extract structured notes via DeepSeek, and push to webhook.
// @host          localhost:9090
// @BasePath      /
func main() {
	_ = godotenv.Load()

	cfg := Config{
		Port:              getEnv("PORT", "9090"),
		DeepSeekKey:       os.Getenv("DEEPSEEK_API_KEY"),
		DeepgramKey:       os.Getenv("DEEPGRAM_API_KEY"),
		DeepgramLanguage:  getEnv("DEEPGRAM_LANGUAGE", "de"),
		SheetWebhookURL:   os.Getenv("WEBHOOK_URL"),
	}

	router := gin.Default()
	router.MaxMultipartMemory = 8 << 20 // 8 MiB

	router.POST("/api/v1/voice-note", handleVoiceNoteUpload(cfg))
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Printf("Server running on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
