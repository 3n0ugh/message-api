package worker

import (
	"context"
	"errors"
	"github.com/3n0ugh/message-api/internal/tools/logger"
	"github.com/3n0ugh/message-api/internal/tools/metrics"
	"sync"
	"time"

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

	s.wg.Add(2)

	go func() {
		defer s.wg.Done()
		s.processInitial()
	}()

	go func() {
		defer func() {
			s.wg.Done()
			metrics.SchedulerRunning.Set(0)
		}()

		for {
			select {
			case <-s.ticker.C:
				s.processRegular()
			case <-s.quit:
				return
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}

	s.ticker.Stop()
	close(s.quit)
	s.running = false

	metrics.SchedulerRunning.Set(0)

	s.mu.Unlock()

	s.wg.Wait()
}

func (s *Scheduler) Wait() {
	s.wg.Wait()
}

func (s *Scheduler) processInitial() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		select {
		case <-s.quit:
			cancel()
		case <-ctx.Done():
		}
	}()

	if err := s.service.RecoverStuckMessages(ctx); err != nil {
		logger.Error("recovering stuck messages", "error", err)
	}

	logger.Info("Processing all unsent messages on startup")

	if err := s.service.ProcessAllUnsent(ctx); err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			logger.Info("Initial processing cancelled")
			return
		}

		logger.Error("processing initial unsent messages", "error", err)
	}
}

func (s *Scheduler) processRegular() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	if err := s.service.RecoverStuckMessages(ctx); err != nil {
		logger.Error("recovering stuck messages", "error", err)
	}

	if err := s.service.ProcessBatch(ctx); err != nil {
		logger.Error("processing regular batch", "error", err)
	}
}
