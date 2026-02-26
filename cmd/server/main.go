package main

import (
	"os"

	"github.com/gin-gonic/gin"

	"github.com/yourusername/ai-voice-agent/internal/handler"
	"github.com/yourusername/ai-voice-agent/internal/provider/telephony"
	"github.com/yourusername/ai-voice-agent/internal/service"
)

func main() {

	r := gin.Default()

	// Initialize services
	conversationService := service.NewConversationService()
	leadService := service.NewLeadAIService()

	// Telephony provider (Twilio)
	twilioProvider := telephony.NewTwilioProvider()

	// Handler
	twilioHandler := handler.NewTwilioHandler(
		conversationService,
		leadService,
		twilioProvider,
	)

	// 🔥 THIS ROUTE IS CRITICAL
	r.POST("/webhook/voice", twilioHandler.HandleVoice)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
