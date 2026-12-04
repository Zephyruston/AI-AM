package workflow

import (
	"context"
	"log"
	"time"
)

type Scheduler struct {
	service  *Service
	interval time.Duration
}

func NewScheduler(service *Service, interval time.Duration) *Scheduler {
	if interval <= 0 {
		interval = 15 * time.Minute
	}
	return &Scheduler{service: service, interval: interval}
}

func (s *Scheduler) Start(ctx context.Context) {
	go func() {
		s.runOnce(ctx)
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.runOnce(ctx)
			}
		}
	}()
}

func (s *Scheduler) RunOnce(ctx context.Context) error {
	return s.service.RunRules(ctx)
}

func (s *Scheduler) runOnce(ctx context.Context) {
	if err := s.service.RunRules(ctx); err != nil {
		log.Printf("workflow rules: %v", err)
	}
}
