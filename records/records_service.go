package records

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

type RecordService struct {
	record storage.RecordStorage
}

var (
	ErrNoRecords    = errors.New("no records found")
	ErrEmptyRecords = errors.New("records can't be empty")
)

func NewRecordService(record storage.RecordStorage) *RecordService {
	return &RecordService{
		record: record,
	}
}

func (s *RecordService) SaveRecord(ctx context.Context, record *storage.SleepRecord) error {
	if err := s.record.SaveRecord(ctx, record); err != nil {
		return fmt.Errorf("failed to save record: %w", err)
	}

	return nil
}

func (s *RecordService) GetRecords(ctx context.Context, userID int64, from, to time.Time) ([]storage.SleepRecord, error) {
	records, err := s.record.GetRecords(ctx, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get records: %w", err)
	}

	return records, nil
}

func (s *RecordService) GetAllRecords(ctx context.Context, userID int64) ([]storage.SleepRecord, error) {
	records, err := s.record.GetAllRecords(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get all records: %w", err)
	}

	return records, nil
}

func (s *RecordService) RemoveRecord(ctx context.Context, userID, recordID int64) error {
	err := s.record.RemoveRecord(ctx, userID, recordID)
	if err != nil {
		if errors.Is(err, storage.ErrRecordNotFound) {
			return ErrNoRecords
		}
		return fmt.Errorf("failed to remove record: %w", err)
	}

	return nil
}

func (s *RecordService) EditRecord(ctx context.Context, record *storage.SleepRecord) error {
	err := s.record.EditRecord(ctx, record)
	if err != nil {
		if errors.Is(err, storage.ErrRecordNotFound) {
			return ErrNoRecords
		}

		return fmt.Errorf("failed to edit record: %w", err)
	}

	return nil
}

func (s *RecordService) SaveRecords(ctx context.Context, records []storage.SleepRecord) error {
	err := s.record.SaveRecords(ctx, records)
	if err != nil {
		if errors.Is(err, storage.ErrRecordsEmpty) {
			return ErrEmptyRecords
		}

		return fmt.Errorf("failed to save many records: %w", err)
	}

	return nil
}
