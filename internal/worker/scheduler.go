package worker

import (
	"context"
	"sync"
	"time"

	"github.com/3n0ugh/message-api/internal/logger"
	"github.com/3n0ugh/message-api/internal/metrics"
	"github.com/3n0ugh/message-api/internal/service"
)

type Scheduler struct {
	service *service.SenderService
	ticker  *time.Ticker
	quit    chan struct{}
	wg      sync.WaitGroup
	mu      sync.Mutex
	running bool
}

func NewScheduler(svc *service.SenderService) *Scheduler {
	return &Scheduler{
		service: svc,
		quit:    make(chan struct{}),
	}
}

func (s *Scheduler) Start(interval time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return
	}

	s.running = true
	metrics.SchedulerRunning.Set(1)
	s.quit = make(chan struct{})
	s.ticker = time.NewTicker(interval)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()

		s.process()

		for {
			select {
			case <-s.ticker.C:
				s.process()
			case <-s.quit:
				return
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	s.ticker.Stop()
	close(s.quit)
	s.running = false
	metrics.SchedulerRunning.Set(0)
}

func (s *Scheduler) process() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	if err := s.service.RecoverStuckMessages(ctx); err != nil {
		logger.Error("recovering stuck messages", "error", err)
	}

	s.service.ProcessBatch(ctx)
}
