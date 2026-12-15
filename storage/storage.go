package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type RecordStorage interface {
	SaveRecord(ctx context.Context, record *SleepRecord) error
	EditRecord(ctx context.Context, record *SleepRecord) error
	RemoveRecord(ctx context.Context, userID, recordID int64) error
	GetRecords(ctx context.Context, userID int64, from, to time.Time) ([]SleepRecord, error)
	SaveRecords(ctx context.Context, records []SleepRecord) error
	GetAllRecords(ctx context.Context, userID int64) ([]SleepRecord, error)
	GetLastRecords(ctx context.Context, userID int64, limit int) ([]SleepRecord, error)
}

type ReminderStorage interface {
	CreateReminder(ctx context.Context, db DBTX, reminder *Reminder) error
	GetReminders(ctx context.Context, db DBTX, userID int64) ([]Reminder, error)
	GetReminder(ctx context.Context, db DBTX, userID, reminderID int64) (Reminder, error)
	UpdateReminder(ctx context.Context, db DBTX, userID int64, reminder *Reminder) error
	DeleteReminder(ctx context.Context, db DBTX, userID, reminderID int64) error
	SetReminderEnabled(ctx context.Context, db DBTX, enabled bool, reminderID, userID int64) error
	GetDueReminders(ctx context.Context, db DBTX) ([]Reminder, error)
	EnableReminder(ctx context.Context, db DBTX, userID, reminderID int64, nextRunAt time.Time) error
	CompleteReminder(ctx context.Context, db DBTX, userID, reminderID int64, nextRunAt time.Time) error
}

type UserStorage interface {
	CreateUser(ctx context.Context, db DBTX, user *User) error
	GetUser(ctx context.Context, db DBTX, id int64) (*User, error)
	DeleteUser(ctx context.Context, db DBTX, id int64) error
	UpdateUser(ctx context.Context, db DBTX, id int64, newTimeZone string) error
}

type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type Reminder struct {
	ID          int64
	UserID      int64
	LocalTime   LocalTime
	Enabled     bool
	NextRunAt   time.Time
	LastSentAt  *time.Time
	CreatedAt   time.Time
	LockedUntil *time.Time
}

type LocalTime struct {
	Hour   int
	Minute int
}

type User struct {
	ID       int64
	TimeZone string
}

type SleepRecord struct {
	ID           int64
	UserID       int64
	FellAsleepAT time.Time
	WokeUpAt     time.Time
}

var ErrNoSavedTime = errors.New("no time saved")

func (t LocalTime) String() string {
	return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
}

func ParseLocalTime(value string) (LocalTime, error) {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return LocalTime{}, err
	}

	return LocalTime{
		Hour:   parsed.Hour(),
		Minute: parsed.Minute(),
	}, nil
}

func ParseLocalTimePostgres(value string) (LocalTime, error) {
	parsed, err := time.Parse("15:04:05", value)
	if err != nil {
		return LocalTime{}, err
	}

	return LocalTime{
		Hour:   parsed.Hour(),
		Minute: parsed.Minute(),
	}, nil
}
