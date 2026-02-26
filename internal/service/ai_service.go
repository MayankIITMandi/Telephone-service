package service

import (
	"context"

	"github.com/yourusername/ai-voice-agent/internal/provider/ai"
)

type AIService struct {
	provider ai.Provider
}

func NewAIService(p ai.Provider) *AIService {
	return &AIService{provider: p}
}

func (s *AIService) GetResponse(ctx context.Context, sessionID, input string) (string, error) {
	return s.provider.GenerateResponse(ctx, sessionID, input)
}
