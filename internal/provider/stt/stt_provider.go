package stt

import "context"

type Provider interface {
	SpeechToText(ctx context.Context, audioURL string) (string, error)
}
