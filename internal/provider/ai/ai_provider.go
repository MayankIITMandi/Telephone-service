package ai

import "context"

type Provider interface {
	GenerateResponse(ctx context.Context, sessionID string, userInput string) (string, error)
}
