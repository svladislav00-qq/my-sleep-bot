package notification

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

type ReminderService struct {
	user     storage.UserStorage
	reminder storage.ReminderStorage
	db       *sql.DB
	clock    Clock
}

var ErrNoReminders = errors.New("no reminders found")

func NewReminderService(user storage.UserStorage, reminder storage.ReminderStorage, db *sql.DB, clock Clock) *ReminderService {
	return &ReminderService{
		user:     user,
		reminder: reminder,
		db:       db,
		clock:    clock,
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

	currentTime := s.clock.Now().In(loc)

	year, month, day := currentTime.Date()
	for i := range reminders {
		nextRun := time.Date(year, month, day, reminders[i].LocalTime.Hour, reminders[i].LocalTime.Minute, 0, 0, loc)

		if !nextRun.After(currentTime) {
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

func (s *ReminderService) DeleteUser(ctx context.Context, userID int64) error {
	err := s.user.DeleteUser(ctx, s.db, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user not found")
		}
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

func (s *ReminderService) GetUser(ctx context.Context, userID int64) (*storage.User, error) {
	user, err := s.user.GetUser(ctx, s.db, userID)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}

		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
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

	currentTime := s.clock.Now().In(loc)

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

func (s *ReminderService) GetReminders(ctx context.Context, userID int64) ([]storage.Reminder, error) {
	reminders, err := s.reminder.GetReminders(ctx, s.db, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reminders: %w", err)
	}

	return reminders, nil
}

func (s *ReminderService) UpdateReminder(ctx context.Context, userID, reminderID int64, text string) error {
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

	currentTime := s.clock.Now().In(loc)

	nextRunAt := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), localTime.Hour, localTime.Minute, 0, 0, loc)

	if !nextRunAt.After(currentTime) {
		nextRunAt = nextRunAt.AddDate(0, 0, 1)
	}

	reminderRecord := &storage.Reminder{
		ID:     reminderID,
		UserID: userID,
		LocalTime: storage.LocalTime{
			Hour:   localTime.Hour,
			Minute: localTime.Minute,
		},
		NextRunAt: nextRunAt,
	}

	if err := s.reminder.UpdateReminder(ctx, s.db, userID, reminderRecord); err != nil {
		return fmt.Errorf("failed to update reminder: %w", err)
	}

	return nil
}

func (s *ReminderService) DeleteReminder(ctx context.Context, userID int64, text string) error {
	reminders, err := s.reminder.GetReminders(ctx, s.db, userID)
	if err != nil {
		return fmt.Errorf("failed to get reminders: %w", err)
	}

	reminderID, err := reminderIDFromText(text, reminders)
	if err != nil {
		return fmt.Errorf("failed to get reminder ID: %w", err)
	}

	if err := s.reminder.DeleteReminder(ctx, s.db, userID, reminderID); err != nil {
		return fmt.Errorf("failed to delete reminder: %w", err)
	}

	return nil
}

func (s *ReminderService) SetReminderEnabled(ctx context.Context, userID, reminderID int64, enabled bool) error {
	if !enabled {
		err := s.reminder.SetReminderEnabled(ctx, s.db, enabled, reminderID, userID)
		if err != nil {
			return fmt.Errorf("failed to set reminder enabled: %w", err)
		}
	} else {
		user, err := s.user.GetUser(ctx, s.db, userID)
		if err != nil {
			return fmt.Errorf("failed to get user data: %w", err)
		}

		loc, err := time.LoadLocation(user.TimeZone)
		if err != nil {
			return fmt.Errorf("failed to get user location: %w", err)
		}

		reminder, err := s.reminder.GetReminder(ctx, s.db, userID, reminderID)
		if err != nil {
			return fmt.Errorf("failed to get reminder: %w", err)
		}

		currentTime := s.clock.Now().In(loc)

		nextRunAt := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), reminder.LocalTime.Hour, reminder.LocalTime.Minute, 0, 0, loc)

		if !nextRunAt.After(currentTime) {
			nextRunAt = nextRunAt.AddDate(0, 0, 1)
		}

		if err := s.reminder.EnableReminder(ctx, s.db, userID, reminderID, nextRunAt); err != nil {
			return fmt.Errorf("failed to enable reminder: %w", err)
		}
	}

	return nil
}

func (s *ReminderService) CompleteReminder(ctx context.Context, userID, reminderID int64) error {
	user, err := s.user.GetUser(ctx, s.db, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	loc, err := time.LoadLocation(user.TimeZone)
	if err != nil {
		return fmt.Errorf("failed to get user location: %w", err)
	}

	reminder, err := s.reminder.GetReminder(ctx, s.db, userID, reminderID)
	if err != nil {
		return fmt.Errorf("failed to get reminder: %w", err)
	}

	currentTime := s.clock.Now().In(loc)

	nextRunAt := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(), reminder.LocalTime.Hour, reminder.LocalTime.Minute, 0, 0, loc)

	if !nextRunAt.After(currentTime) {
		nextRunAt = nextRunAt.AddDate(0, 0, 1)
	}

	if err := s.reminder.CompleteReminder(ctx, s.db, userID, reminderID, nextRunAt); err != nil {
		return fmt.Errorf("failed to update reminder completed: %w", err)
	}

	return nil
}

func (s *ReminderService) GetDueReminders(ctx context.Context) ([]storage.Reminder, error) {
	return s.reminder.GetDueReminders(ctx, s.db)
}

func reminderIDFromText(text string, reminders []storage.Reminder) (int64, error) {
	index, err := strconv.Atoi(text)
	if err != nil {
		return -1, fmt.Errorf("failed to parse index: %w", err)
	}

	index -= 1

	if index < 0 || index >= len(reminders) {
		return -1, fmt.Errorf("unexpected index")
	}

	return reminders[index].ID, nil
}
