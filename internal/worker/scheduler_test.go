package worker

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/3n0ugh/message-api/internal/domain"
	"github.com/3n0ugh/message-api/internal/service"
	"github.com/google/uuid"
)

type mockMessageRepository struct {
	resetStuckError error
	countError      error
	getUnsentError  error
	getUnsentMsgs   []domain.Message
	resetStuckCount int64
	countUnsent     int64
}

func (m *mockMessageRepository) GetUnsentMessages(ctx context.Context, limit int32) ([]domain.Message, error) {
	return m.getUnsentMsgs, m.getUnsentError
}

func (m *mockMessageRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.MessageStatus) error {
	return nil
}

func (m *mockMessageRepository) UpdateStatusWithRetry(ctx context.Context, id uuid.UUID, status domain.MessageStatus) error {
	return nil
}

func (m *mockMessageRepository) MarkAsSent(ctx context.Context, id uuid.UUID, externalID string) error {
	return nil
}

func (m *mockMessageRepository) GetSentMessages(ctx context.Context, limit int32, cursor *time.Time) ([]domain.Message, error) {
	return nil, nil
}

func (m *mockMessageRepository) ResetStuckProcessingMessages(ctx context.Context) (int64, error) {
	return m.resetStuckCount, m.resetStuckError
}

func (m *mockMessageRepository) CountUnsentMessages(ctx context.Context) (int64, error) {
	return m.countUnsent, m.countError
}

type mockMessageCacheRepository struct{}

func (m *mockMessageCacheRepository) SaveSentMessage(ctx context.Context, id uuid.UUID, externalID string) error {
	return nil
}

func (m *mockMessageCacheRepository) GetSentMessage(ctx context.Context, id uuid.UUID) (string, error) {
	return "", nil
}

func TestNewScheduler(t *testing.T) {
	repo := &mockMessageRepository{}
	cache := &mockMessageCacheRepository{}
	svc := service.NewSenderService(repo, cache, "http://test", 2)
	scheduler := NewScheduler(svc)

	if scheduler == nil {
		t.Fatal("NewScheduler returned nil")
	}
	if scheduler.service == nil {
		t.Error("service not set correctly")
	}
	if scheduler.quit == nil {
		t.Error("quit channel not initialized")
	}
	if scheduler.running {
		t.Error("scheduler should not be running initially")
	}
}

func TestScheduler_Start(t *testing.T) {
	tests := []struct {
		repo           *mockMessageRepository
		validateResult func(*testing.T, *Scheduler)
		name           string
		interval       time.Duration
	}{
		{
			name:     "scheduler starts successfully",
			interval: 100 * time.Millisecond,
			repo: &mockMessageRepository{
				countUnsent: 0,
			},
			validateResult: func(t *testing.T, s *Scheduler) {
				time.Sleep(200 * time.Millisecond)
				s.mu.Lock()
				running := s.running
				s.mu.Unlock()

				if !running {
					t.Error("scheduler should be running")
				}
			},
		},
		{
			name:     "scheduler does not start if already running",
			interval: 100 * time.Millisecond,
			repo:     &mockMessageRepository{},
			validateResult: func(t *testing.T, s *Scheduler) {
				s.Start(100 * time.Millisecond)
				time.Sleep(50 * time.Millisecond)

				s.mu.Lock()
				running := s.running
				s.mu.Unlock()

				if !running {
					t.Error("scheduler should still be running")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.repo
			if repo == nil {
				repo = &mockMessageRepository{}
			}
			cache := &mockMessageCacheRepository{}
			svc := service.NewSenderService(repo, cache, "http://test", 2)
			scheduler := NewScheduler(svc)
			scheduler.Start(tt.interval)

			if tt.validateResult != nil {
				tt.validateResult(t, scheduler)
			}

			scheduler.Stop()
			scheduler.Wait()
		})
	}
}

func TestScheduler_Stop(t *testing.T) {
	repo := &mockMessageRepository{}
	cache := &mockMessageCacheRepository{}
	svc := service.NewSenderService(repo, cache, "http://test", 2)
	scheduler := NewScheduler(svc)
	scheduler.Start(100 * time.Millisecond)

	time.Sleep(50 * time.Millisecond)

	scheduler.Stop()
	scheduler.Wait()

	scheduler.mu.Lock()
	running := scheduler.running
	scheduler.mu.Unlock()

	if running {
		t.Error("scheduler should not be running after Stop")
	}
}

func TestScheduler_Stop_WhenNotRunning(t *testing.T) {
	repo := &mockMessageRepository{}
	cache := &mockMessageCacheRepository{}
	svc := service.NewSenderService(repo, cache, "http://test", 2)
	scheduler := NewScheduler(svc)

	scheduler.Stop()

	scheduler.mu.Lock()
	running := scheduler.running
	scheduler.mu.Unlock()

	if running {
		t.Error("scheduler should not be running")
	}
}

func TestScheduler_Wait(t *testing.T) {
	repo := &mockMessageRepository{}
	cache := &mockMessageCacheRepository{}
	svc := service.NewSenderService(repo, cache, "http://test", 2)
	scheduler := NewScheduler(svc)
	scheduler.Start(100 * time.Millisecond)

	done := make(chan bool)
	go func() {
		scheduler.Wait()
		done <- true
	}()

	scheduler.Stop()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Error("Wait should complete after Stop")
	}
}

func TestScheduler_ConcurrentStartStop(t *testing.T) {
	repo := &mockMessageRepository{}
	cache := &mockMessageCacheRepository{}
	svc := service.NewSenderService(repo, cache, "http://test", 2)
	scheduler := NewScheduler(svc)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			scheduler.Start(100 * time.Millisecond)
		}()
	}

	wg.Wait()
	time.Sleep(50 * time.Millisecond)

	scheduler.mu.Lock()
	running := scheduler.running
	scheduler.mu.Unlock()

	if !running {
		t.Error("scheduler should be running")
	}

	scheduler.Stop()
	scheduler.Wait()
}
