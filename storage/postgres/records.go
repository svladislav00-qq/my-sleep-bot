package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

type Storage struct {
	db *sql.DB
}

func NewRecordRepo(dsn string) (*Storage, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("can't open database: %w", err)
	}

	if err := db.PingContext(context.Background()); err != nil {
		db.Close()
		return nil, fmt.Errorf("can't connect to database: %w", err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) DB() *sql.DB {
	return s.db
}

func (s *Storage) SaveRecord(ctx context.Context, record *storage.SleepRecord) error {
	q := `INSERT INTO records (user_id, fell_sleep, woke_up) 
	VALUES ($1, $2, $3)
	RETURNING id
	`

	if _, err := s.db.ExecContext(ctx, q, record.UserID, record.FellAsleepAT, record.WokeUpAt); err != nil {
		return fmt.Errorf("can't save record: %w", err)
	}

	return nil
}

func (s *Storage) EditRecord(ctx context.Context, record *storage.SleepRecord) error {
	q := `
		UPDATE records
		SET fell_sleep = $1, woke_up = $2 
		WHERE id = $3 AND user_id = $4 
		`

	res, err := s.db.ExecContext(ctx, q, record.FellAsleepAT, record.WokeUpAt, record.ID, record.UserID)
	if err != nil {
		return fmt.Errorf("can't edit record: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't check edited record: %w", err)
	}

	if count == 0 {
		return storage.ErrRecordNotFound
	}

	return nil
}

func (s *Storage) RemoveRecord(ctx context.Context, userID, recordID int64) error {
	q := `DELETE FROM records
		WHERE id = $1 AND user_id = $2`

	res, err := s.db.ExecContext(ctx, q, recordID, userID)
	if err != nil {
		return fmt.Errorf("can't delete record: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't check deleted record: %w", err)
	}

	if count == 0 {
		return storage.ErrRecordNotFound
	}

	return nil
}

func (s *Storage) GetRecords(ctx context.Context, userID int64, from, to time.Time) ([]storage.SleepRecord, error) {
	q := `
		SELECT id, fell_sleep, woke_up FROM records
		WHERE user_id = $1 AND fell_sleep >= $2 AND fell_sleep < $3
		ORDER BY fell_sleep
	`

	rows, err := s.db.QueryContext(ctx, q, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("can't get records: %w", err)
	}
	defer rows.Close()

	records := make([]storage.SleepRecord, 0)
	for rows.Next() {
		var record storage.SleepRecord
		if err := rows.Scan(&record.ID, &record.FellAsleepAT, &record.WokeUpAt); err != nil {
			return nil, fmt.Errorf("can't get records: %w", err)
		}

		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("can't get records: %w", err)
	}

	return records, nil
}

func (s *Storage) SaveRecords(ctx context.Context, records []storage.SleepRecord) error {
	if len(records) == 0 {
		return storage.ErrRecordsEmpty
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer tx.Rollback()

	query := `INSERT INTO records (user_id, fell_sleep, woke_up) 
	VALUES ($1, $2, $3)
	RETURNING id
	`

	for _, record := range records {
		_, err := tx.ExecContext(
			ctx,
			query,
			record.UserID,
			record.FellAsleepAT,
			record.WokeUpAt,
		)

		if err != nil {
			return fmt.Errorf("save sleep record: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (s *Storage) GetAllRecords(ctx context.Context, userID int64) ([]storage.SleepRecord, error) {
	q := `
		SELECT id, fell_sleep, woke_up FROM records
		WHERE user_id = $1
		ORDER BY fell_sleep
	`

	rows, err := s.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("can't get records: %w", err)
	}
	defer rows.Close()

	records := make([]storage.SleepRecord, 0)
	for rows.Next() {
		var record storage.SleepRecord
		if err := rows.Scan(&record.ID, &record.FellAsleepAT, &record.WokeUpAt); err != nil {
			return nil, fmt.Errorf("failed to scan records: %w", err)
		}

		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("can't get records: %w", err)
	}

	return records, nil
}

func (s *Storage) GetLastRecords(ctx context.Context, userID int64, limit int) ([]storage.SleepRecord, error) {
	q := `
		SELECT id, fell_sleep, woke_up FROM (
			SELECT id, fell_sleep, woke_up 
			FROM records
			WHERE user_id = $1
			ORDER BY fell_sleep DESC, id DESC
			LIMIT $2
		) AS recent
		ORDER BY fell_sleep ASC, id ASC;
	`

	rows, err := s.db.QueryContext(ctx, q, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("can't get records: %w", err)
	}

	defer rows.Close()

	records := make([]storage.SleepRecord, 0)

	for rows.Next() {
		var record storage.SleepRecord
		if err := rows.Scan(&record.ID, &record.FellAsleepAT, &record.WokeUpAt); err != nil {
			return nil, fmt.Errorf("failed to scan records: %w", err)
		}

		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("can't get records: %w", err)
	}

	return records, nil
}
