package tts

import "context"

type Provider interface {
	TextToSpeech(ctx context.Context, text string) (string, error)
}
