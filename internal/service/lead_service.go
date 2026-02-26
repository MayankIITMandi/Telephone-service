package service

import "github.com/yourusername/ai-voice-agent/internal/domain"

type LeadService struct{}

func NewLeadService() *LeadService {
	return &LeadService{}
}

func (s *LeadService) BuildLead(conv *domain.Conversation) *domain.Lead {
	return &domain.Lead{
		Name:        conv.Name,
		Company:     conv.Company,
		Requirement: conv.Requirement,
		Budget:      conv.Budget,
		Timeline:    conv.Timeline,
	}
}
