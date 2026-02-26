package crm

import (
	"context"

	"github.com/yourusername/ai-voice-agent/internal/domain"
)

type Provider interface {
	CreateLead(ctx context.Context, lead *domain.Lead) error
}
