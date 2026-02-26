package crm

import (
	"context"
	"fmt"

	"github.com/yourusername/ai-voice-agent/internal/domain"
)

type DummyCRM struct{}

func NewDummyCRM() *DummyCRM {
	return &DummyCRM{}
}

func (d *DummyCRM) CreateLead(ctx context.Context, lead *domain.Lead) error {
	fmt.Println("Lead stored in CRM:", lead)
	return nil
}
