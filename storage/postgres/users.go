package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

type UserRepository struct{}

func NewUserRepo() *UserRepository {
	return &UserRepository{}
}

func (s *UserRepository) CreateUser(ctx context.Context, db storage.DBTX, user *storage.User) error {
	q := `
		INSERT INTO users (id, timezone)
		VALUES ($1, $2)
		ON CONFLICT (id) DO NOTHING;
	`

	_, err := db.ExecContext(ctx, q, user.ID, user.TimeZone)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (s *UserRepository) GetUser(ctx context.Context, db storage.DBTX, id int64) (*storage.User, error) {
	q := `
		SELECT id, timezone FROM users
		WHERE id = $1
	`

	row := db.QueryRowContext(ctx, q, id)

	var user storage.User
	err := row.Scan(&user.ID, &user.TimeZone)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, fmt.Errorf("failed to scan user: %w", err)
	}

	return &user, nil
}

func (s *UserRepository) DeleteUser(ctx context.Context, db storage.DBTX, id int64) error {
	q := `
		DELETE FROM users
		WHERE id = $1
	`

	res, err := db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("can't delete user: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't check deleted user: %w", err)
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *UserRepository) UpdateUser(ctx context.Context, db storage.DBTX, id int64, newTimeZone string) error {
	q := `
		UPDATE users
		SET timezone = $1
		WHERE id = $2
	`

	res, err := db.ExecContext(ctx, q, newTimeZone, id)
	if err != nil {
		return fmt.Errorf("failed to update time zone: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to update timezone: %w", err)
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}
