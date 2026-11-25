package notification

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/svladilsav00-qq/my-sleep-bot/storage"
	"github.com/svladilsav00-qq/my-sleep-bot/storage/postgres"
)

type ReminderService struct {
	user     *postgres.UserRepository
	reminder *postgres.ReminderRepository
	db       *sql.DB
}

func NewReminderService(user *postgres.UserRepository, reminder *postgres.ReminderRepository, db *sql.DB) *ReminderService {
	return &ReminderService{
		user:     user,
		reminder: reminder,
		db:       db,
	}
}

func (s *ReminderService) CreateUser(ctx context.Context, timeZone string, userID int64) error {
	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return fmt.Errorf("failed to check time zone: %w", err)
	}

	user := &storage.User{
		ID:       userID,
		TimeZone: loc.String(),
	}

	if err := s.user.CreateUser(ctx, s.db, user); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (s *ReminderService) CreateReminder(ctx context.Context, text string, userID int64) error {
	localTime, err := storage.ParseLocalTime(text)
	if err != nil {
		return fmt.Errorf("incorrect time format: %w", err)
	}

	data, err := s.user.GetUser(ctx, s.db, userID)
	if err != nil {
		return fmt.Errorf("failed to get user data: %w", err)
	}

	loc, err := time.LoadLocation(data.TimeZone)
	if err != nil {
		return fmt.Errorf("failed to load location: %w", err)
	}

	currentTime := time.Now().In(loc)

	nextRunAt := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), localTime.Hour, localTime.Minute, 0, 0, loc)

	if !nextRunAt.After(currentTime) {
		nextRunAt = nextRunAt.AddDate(0, 0, 1)
	}

	reminderRecord := &storage.Reminder{
		UserID: userID,
		LocalTime: storage.LocalTime{
			Hour:   localTime.Hour,
			Minute: localTime.Minute,
		},
		NextRunAt: nextRunAt,
	}

	if err := s.reminder.CreateReminder(ctx, s.db, reminderRecord); err != nil {
		return fmt.Errorf("failed to save reminder: %w", err)
	}

	return nil
}

func (s *ReminderService) UpdateUser(ctx context.Context, timeZone string, userID int64) error {
	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return fmt.Errorf("failed to check time zone: %w", err)
	}

	user, err := s.user.GetUser(ctx, s.db, userID)
	if err != nil {
		return err
	}

	reminders, err := s.reminder.GetReminders(ctx, s.db, user.ID)
	if err != nil {
		return err
	}

	currentTime := time.Now().In(loc)

	year, month, day := currentTime.Date()
	for i := range reminders {
		nextRun := time.Date(year, month, day, reminders[i].LocalTime.Hour, reminders[i].LocalTime.Minute, 0, 0, loc)

		if nextRun.Before(currentTime) {
			nextRun = nextRun.AddDate(0, 0, 1)
		}
		reminders[i].NextRunAt = nextRun
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	err = s.user.UpdateUser(ctx, tx, user.ID, loc.String())
	if err != nil {
		return err
	}

	for _, reminder := range reminders {
		err := s.reminder.UpdateReminder(ctx, tx, userID, &reminder)
		if err != nil {
			return err
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
