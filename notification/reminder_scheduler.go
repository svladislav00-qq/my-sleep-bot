package notification

import (
	"context"
	"log/slog"
	"time"
)

type reminderProcessor interface {
	ProcessDueReminders(ctx context.Context) error
}

type ReminderScheduler struct {
	worker   reminderProcessor
	interval time.Duration
}

func NewReminderScheduler(worker reminderProcessor, interval time.Duration) *ReminderScheduler {
	return &ReminderScheduler{
		worker:   worker,
		interval: interval,
	}
}

func (s *ReminderScheduler) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := s.worker.ProcessDueReminders(ctx); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}

				slog.ErrorContext(ctx, "failed to process due reminders", "error", err)
			}
		}
	}
}
