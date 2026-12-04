package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

type ReminderRepository struct{}

func NewReminderRepo() *ReminderRepository {
	return &ReminderRepository{}
}

func (s *ReminderRepository) CreateReminder(ctx context.Context, db storage.DBTX, reminder *storage.Reminder) error {
	q := `
		INSERT INTO reminders (user_id, local_time, next_run_at)
		VALUES($1, $2, $3)
		RETURNING id
	`

	row := db.QueryRowContext(ctx, q, reminder.UserID, reminder.LocalTime.String(), reminder.NextRunAt)

	if err := row.Scan(&reminder.ID); err != nil {
		return fmt.Errorf("can't check id for new reminder: %w", err)
	}

	return nil
}

func (s *ReminderRepository) GetReminders(ctx context.Context, db storage.DBTX, userID int64) ([]storage.Reminder, error) {
	q := `
		SELECT local_time, enabled, id, next_run_at FROM reminders
		WHERE user_id = $1
		ORDER BY local_time
	`

	rows, err := db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("can't get reminder: %w", err)
	}
	defer rows.Close()

	reminders := make([]storage.Reminder, 0)

	for rows.Next() {
		var reminder storage.Reminder
		var localTime string

		if err := rows.Scan(&localTime, &reminder.Enabled, &reminder.ID, &reminder.NextRunAt); err != nil {
			return nil, fmt.Errorf("can't get reminder: %w", err)
		}

		parsedTime, err := time.Parse("15:04:05", localTime)
		if err != nil {
			return nil, fmt.Errorf("failed to parse local time: %w", err)
		}

		reminder.LocalTime = storage.LocalTime{
			Hour:   parsedTime.Hour(),
			Minute: parsedTime.Minute(),
		}

		reminders = append(reminders, reminder)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("can't get reminder: %w", err)
	}

	return reminders, nil
}

func (s *ReminderRepository) UpdateReminder(ctx context.Context, db storage.DBTX, userID int64, reminder *storage.Reminder) error {
	q := `
		UPDATE reminders
		SET local_time = $1, next_run_at = $2
		WHERE id = $3 AND user_id = $4
	`

	res, err := db.ExecContext(ctx, q, reminder.LocalTime, reminder.NextRunAt, reminder.ID, userID)
	if err != nil {
		return fmt.Errorf("can't update remind: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't check edited reminder: %w", err)
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *ReminderRepository) DeleteReminder(ctx context.Context, db storage.DBTX, userID, reminderID int64) error {
	q := `
		DELETE FROM reminders
		WHERE id = $1 AND user_id = $2
	`

	res, err := db.ExecContext(ctx, q, reminderID, userID)
	if err != nil {
		return fmt.Errorf("can't delete reminder: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't check deleted record: %w", err)
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *ReminderRepository) GetDueReminders(ctx context.Context, db storage.DBTX) ([]storage.Reminder, error) {
	q := `
		WITH due_reminders AS (
		SELECT id FROM reminders
		WHERE enabled = TRUE
			AND next_run_at <= NOW()
			AND (locked_until IS NULL OR locked_until <= NOW())
		ORDER BY next_run_at
		LIMIT 15
		FOR UPDATE SKIP LOCKED
		)
		UPDATE reminders AS r
		SET locked_until = NOW() + INTERVAL '30 seconds'
		FROM due_reminders AS d
		WHERE r.id = d.id
		RETURNING
			r.id,
			r.user_id,
			r.local_time,
			r.next_run_at,
			r.last_sent_at,
			r.locked_until;
	`

	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("can't get reminders: %w", err)
	}
	defer rows.Close()

	var reminders []storage.Reminder
	for rows.Next() {
		var reminder storage.Reminder
		var localTime string
		if err := rows.Scan(&reminder.ID, &reminder.UserID, &localTime, &reminder.NextRunAt, &reminder.LastSentAt, &reminder.LockedUntil); err != nil {
			return nil, fmt.Errorf("can't get reminder: %w", err)
		}

		parsedTime, err := storage.ParseLocalTimePostgres(localTime)
		if err != nil {
			return nil, fmt.Errorf("failed to parse time: %w", err)
		}

		reminder.LocalTime = storage.LocalTime{
			Hour:   parsedTime.Hour,
			Minute: parsedTime.Minute,
		}

		reminders = append(reminders, reminder)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("can't get reminders: %w", rows.Err())
	}

	return reminders, nil
}

func (s *ReminderRepository) SetReminderEnabled(ctx context.Context, db storage.DBTX, enabled bool, reminderID, userID int64) error {
	q := `
		UPDATE reminders
		SET enabled = $1
		WHERE id = $2 AND user_id = $3
	`

	res, err := db.ExecContext(ctx, q, enabled, reminderID, userID)
	if err != nil {
		return fmt.Errorf("can't update remind: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't check edited reminder: %w", err)
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *ReminderRepository) GetReminder(ctx context.Context, db storage.DBTX, userID, reminderID int64) (storage.Reminder, error) {
	q := `
		SELECT id, user_id, local_time, next_run_at, enabled FROM reminders
		WHERE user_id = $1 AND id = $2
	`

	row := db.QueryRowContext(ctx, q, userID, reminderID)
	var res storage.Reminder
	var localTime string

	err := row.Scan(&res.ID, &res.UserID, &localTime, &res.NextRunAt, &res.Enabled)
	if err != nil {
		return storage.Reminder{}, fmt.Errorf("failed to scan reminder: %w", err)
	}

	parsedTime, err := time.Parse("15:04:05", localTime)
	if err != nil {
		return storage.Reminder{}, fmt.Errorf("failed to parse local time: %w", err)
	}

	res.LocalTime = storage.LocalTime{
		Hour:   parsedTime.Hour(),
		Minute: parsedTime.Minute(),
	}

	return res, nil
}

func (s *ReminderRepository) EnableReminder(ctx context.Context, db storage.DBTX, userID, reminderID int64, nextRunAt time.Time) error {
	q := `
        UPDATE reminders
        SET enabled = TRUE, next_run_at = $1
        WHERE id = $2 AND user_id = $3
    `

	res, err := db.ExecContext(ctx, q, nextRunAt, reminderID, userID)
	if err != nil {
		return fmt.Errorf("can't enable reminder: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't check enabled reminder: %w", err)
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *ReminderRepository) CompleteReminder(ctx context.Context, db storage.DBTX, userID, reminderID int64, nextRunAt time.Time) error {
	q := `
		UPDATE reminders
		SET
			last_sent_at = NOW(),
			next_run_at = $1,
			locked_until = NULL
		WHERE id = $2 AND user_id = $3
	`

	res, err := db.ExecContext(ctx, q, nextRunAt, reminderID, userID)
	if err != nil {
		return fmt.Errorf("failed to update complete reminder: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't check completed reminder: %w", err)
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}
