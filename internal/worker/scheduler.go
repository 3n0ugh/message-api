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
		defer func() {
			s.wg.Done()
			metrics.SchedulerRunning.Set(0)
		}()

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

func (s *Scheduler) process() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if err := s.service.RecoverStuckMessages(ctx); err != nil {
		logger.Error("recovering stuck messages", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.quit:
			return
		default:
		}

		if err := s.service.ProcessBatch(ctx); err != nil {
			logger.Error("processing batch", "error", err)
			return
		}

		messages, err := s.service.GetUnsentCount(ctx)
		if err != nil {
			logger.Error("checking unsent count", "error", err)
			return
		}

		if messages == 0 {
			return
		}
	}
}
