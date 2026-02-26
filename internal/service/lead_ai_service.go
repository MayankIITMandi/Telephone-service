package service

import (
	"context"
	"encoding/json"

	"github.com/yourusername/ai-voice-agent/internal/domain"
	"github.com/yourusername/ai-voice-agent/internal/provider/ai"
)

type LeadAIService struct {
	provider ai.Provider
}

func NewLeadAIService(p ai.Provider) *LeadAIService {
	return &LeadAIService{provider: p}
}

func (s *LeadAIService) Extract(ctx context.Context, transcript string) (*domain.LeadExtraction, error) {

	prompt := `
You are a marketing lead qualification assistant.
Extract fields into JSON:
name, company, requirement, budget, timeline, is_complete, next_question.
Only return JSON.
Conversation:
` + transcript

	response, err := s.provider.GenerateResponse(ctx, "lead-session", prompt)
	if err != nil {
		return nil, err
	}

	var extraction domain.LeadExtraction
	err = json.Unmarshal([]byte(response), &extraction)
	if err != nil {
		return nil, err
	}

	return &extraction, nil
}
