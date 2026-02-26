package service

import (
	"context"
	"time"

	"github.com/yourusername/ai-voice-agent/internal/provider/cache"
)

type AnalyticsService struct {
	cache cache.Provider
}

func NewAnalyticsService(c cache.Provider) *AnalyticsService {
	return &AnalyticsService{cache: c}
}

func (s *AnalyticsService) Increment(ctx context.Context, key string) error {
	return s.cache.Set(ctx, key, []byte("1"), 24*time.Hour)
}
