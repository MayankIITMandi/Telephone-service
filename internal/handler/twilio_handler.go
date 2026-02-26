package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/ai-voice-agent/internal/provider/crm"
	"github.com/yourusername/ai-voice-agent/internal/provider/telephony"
	"github.com/yourusername/ai-voice-agent/internal/service"
)

type TwilioHandler struct {
	conversationService *service.ConversationService
	leadService         *service.LeadAIServices
	twilio              telephony.Provider
	crmProvider         crm.Provider
}

func NewTwilioHandler(
	cs *service.ConversationService,
	ls *service.LeadAIServices,
	tp telephony.Provider,
) *TwilioHandler {
	return &TwilioHandler{
		conversationService: cs,
		leadService:         ls,
		twilio:              tp,
	}
}

func (h *TwilioHandler) HandleVoice(c *gin.Context) {

	sessionID := c.PostForm("CallSid")
	userSpeech := c.PostForm("SpeechResult")

	conv := h.conversationService.GetOrCreate(sessionID)

	if userSpeech == "" {
		xml, _ := h.twilio.BuildGatherResponse("Hello, how can we help you with marketing today?")
		c.Data(http.StatusOK, "application/xml", []byte(xml))
		return
	}

	conv.Transcript += "\nUser: " + userSpeech

	extraction, err := h.leadService.Extract(c, conv.Transcript)
	if err != nil {
		xml, _ := h.twilio.BuildVoiceResponse("Sorry, something went wrong.")
		c.Data(http.StatusOK, "application/xml", []byte(xml))
		return
	}

	if extraction.IsComplete {
		lead := h.leadService.BuildLeadFromExtraction(extraction)
		_ = lead
		xml, _ := h.twilio.BuildVoiceResponse("Thank you. Our team will contact you soon.")
		c.Data(http.StatusOK, "application/xml", []byte(xml))
		return
	}

	xml, _ := h.twilio.BuildGatherResponse(extraction.NextQuestion)
	c.Data(http.StatusOK, "application/xml", []byte(xml))
}
