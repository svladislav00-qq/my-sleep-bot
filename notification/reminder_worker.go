package notification

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

type reminderService interface {
	GetDueReminders(ctx context.Context) ([]storage.Reminder, error)
	CompleteReminder(ctx context.Context, userID, reminderID int64) error
}
type telegramSender interface {
	SendMessage(ctx context.Context, chatID int64, text string) error
}

type ReminderWorker struct {
	reminderServices reminderService
	telegramClient   telegramSender
	interval         time.Duration
}

func NewReminderWorker(reminderService reminderService, telegramClient telegramSender) *ReminderWorker {
	return &ReminderWorker{
		reminderServices: reminderService,
		telegramClient:   telegramClient,
	}
}

func (w *ReminderWorker) ProcessDueReminders(ctx context.Context) error {
	reminders, err := w.reminderServices.GetDueReminders(ctx)
	if err != nil {
		return fmt.Errorf("failed to get due reminders: %w", err)
	}

	if len(reminders) == 0 {
		return nil
	}

	for _, reminder := range reminders {
		if err := ctx.Err(); err != nil {
			return err
		}

		err := w.telegramClient.SendMessage(ctx, reminder.UserID, "Привет, друг!\nНе забудь сегодня записать время о сне\nХорошего тебе дня🧡")
		if err != nil {
			slog.ErrorContext(
				ctx, "failed to send reminder",
				"user_id", reminder.UserID,
				"reminder_id", reminder.ID,
				"error", err,
			)

			continue
		}

		if err := w.reminderServices.CompleteReminder(ctx, reminder.UserID, reminder.ID); err != nil {
			slog.ErrorContext(
				ctx, "failed to complete reminder",
				"reminder_id", reminder.ID,
				"error", err,
			)

			continue
		}
	}

	return nil
}
