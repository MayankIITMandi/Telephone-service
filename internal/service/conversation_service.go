package service

import (
	"sync"

	"github.com/yourusername/ai-voice-agent/internal/domain"
)

type ConversationService struct {
	store map[string]*domain.Conversation
	mu    sync.RWMutex
}

func NewConversationService() *ConversationService {
	return &ConversationService{
		store: make(map[string]*domain.Conversation),
	}
}

func (s *ConversationService) GetOrCreate(sessionID string) *domain.Conversation {
	s.mu.Lock()
	defer s.mu.Unlock()

	if conv, exists := s.store[sessionID]; exists {
		return conv
	}

	conv := &domain.Conversation{
		SessionID:  sessionID,
		Transcript: "",
	}

	s.store[sessionID] = conv
	return conv
}

func (s *ConversationService) NextPrompt(conv *domain.Conversation, input string) string {

	switch conv.State {

	case domain.StateAskName:
		conv.Name = input
		conv.State = domain.StateAskCompany
		return "Thanks. What is your company name?"

	case domain.StateAskCompany:
		conv.Company = input
		conv.State = domain.StateAskRequirement
		return "What marketing service are you looking for?"

	case domain.StateAskRequirement:
		conv.Requirement = input
		conv.State = domain.StateAskBudget
		return "What is your approximate budget?"

	case domain.StateAskBudget:
		conv.Budget = input
		conv.State = domain.StateAskTimeline
		return "When are you planning to start?"

	case domain.StateAskTimeline:
		conv.Timeline = input
		conv.State = domain.StateConfirm
		return "Thank you. Our team will contact you shortly."

	case domain.StateConfirm:
		conv.State = domain.StateComplete
		return "Conversation completed."

	default:
		return "Invalid state."
	}
}
