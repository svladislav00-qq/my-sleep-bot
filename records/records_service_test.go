package records

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/svladilsav00-qq/my-sleep-bot/mocks"
	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

func TestSaveRecordSuccess(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	record := &storage.SleepRecord{
		ID:           10,
		FellAsleepAT: time.Date(2026, 11, 9, 23, 00, 0, 0, loc),
		WokeUpAt:     time.Date(2026, 11, 10, 8, 0, 0, 0, loc),
	}

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().SaveRecord(mock.Anything, record).Return(nil).Once()

	recordService := NewRecordService(recordsStorage)

	err = recordService.SaveRecord(ctx, record)
	require.NoError(t, err)
}

func TestSaveRecordDBError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	record := &storage.SleepRecord{
		ID:           10,
		FellAsleepAT: time.Date(2026, 11, 9, 23, 00, 0, 0, loc),
		WokeUpAt:     time.Date(2026, 11, 10, 8, 0, 0, 0, loc),
	}

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().SaveRecord(mock.Anything, mock.Anything).Return(dbErr).Once()

	recordService := NewRecordService(recordsStorage)

	err = recordService.SaveRecord(ctx, record)
	require.ErrorIs(t, err, dbErr)
	require.ErrorContains(t, err, "failed to save record")
}

func TestGetRecordsSuccess(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	records := []storage.SleepRecord{
		{
			ID:           10,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 9, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 10, 8, 0, 0, 0, loc),
		},
		{
			ID:           11,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 10, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 11, 8, 0, 0, 0, loc),
		},
		{
			ID:           12,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 9, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 10, 8, 0, 0, 0, loc),
		},
	}

	userID := int64(123)

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	from := time.Date(2026, 8, 10, 23, 00, 0, 0, loc)
	to := time.Date(2026, 12, 10, 23, 00, 0, 0, loc)

	recordsStorage.EXPECT().GetRecords(mock.Anything, userID, from, to).Return(records, nil).Once()

	recordService := NewRecordService(recordsStorage)

	got, err := recordService.GetRecords(ctx, userID, from, to)

	require.NoError(t, err)
	require.NotEmpty(t, got)
}

func TestGetRecordsEmptyRecords(t *testing.T) {
	records := make([]storage.SleepRecord, 0)

	userID := int64(123)
	from := time.Now().Add(-4 * 24 * time.Hour)
	to := time.Now()

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().GetRecords(mock.Anything, userID, from, to).Return(records, nil).Once()

	recordService := NewRecordService(recordsStorage)

	got, err := recordService.GetRecords(ctx, userID, from, to)
	require.NoError(t, err)

	require.Empty(t, got)
}

func TestGetRecordsDBError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	userID := int64(123)

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().GetRecords(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil, dbErr).Once()

	recordService := NewRecordService(recordsStorage)

	got, err := recordService.GetRecords(ctx, userID, time.Now().Add(4*24*time.Hour), time.Now())
	require.Nil(t, got)
	require.ErrorIs(t, err, dbErr)
	require.ErrorContains(t, err, "failed to get record")
}

func TestGetAllRecordsSuccess(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	records := []storage.SleepRecord{
		{
			ID:           10,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 11, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 12, 8, 0, 0, 0, loc),
		},
		{
			ID:           11,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 10, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 11, 8, 0, 0, 0, loc),
		},
		{
			ID:           12,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 9, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 10, 8, 0, 0, 0, loc),
		},
	}

	userID := int64(123)

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().GetAllRecords(mock.Anything, mock.Anything).Return(records, nil).Once()

	recordService := NewRecordService(recordsStorage)

	got, err := recordService.GetAllRecords(ctx, userID)

	require.NoError(t, err)
	require.NotEmpty(t, got)
}

func TestGetAllRecordsEmptyRecords(t *testing.T) {
	records := make([]storage.SleepRecord, 0)

	userID := int64(123)

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().GetAllRecords(mock.Anything, mock.Anything).Return(records, nil).Once()

	recordService := NewRecordService(recordsStorage)

	got, err := recordService.GetAllRecords(ctx, userID)
	require.NoError(t, err)

	require.Empty(t, got)
}

func TestGetAllRecordsDBError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	userID := int64(123)

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().GetAllRecords(mock.Anything, mock.Anything).Return(nil, dbErr).Once()

	recordService := NewRecordService(recordsStorage)

	got, err := recordService.GetAllRecords(ctx, userID)
	require.Nil(t, got)
	require.ErrorIs(t, err, dbErr)
	require.ErrorContains(t, err, "failed to get all records")
}

func TestRemoveRecordSuccess(t *testing.T) {
	recordID := int64(52)
	userID := int64(123)

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().RemoveRecord(mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()

	recordService := NewRecordService(recordsStorage)

	err := recordService.RemoveRecord(ctx, userID, recordID)
	require.NoError(t, err)
}

func TestRemoveRecordNotFound(t *testing.T) {
	recordID := int64(52)
	userID := int64(123)

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().RemoveRecord(mock.Anything, mock.Anything, mock.Anything).Return(storage.ErrRecordNotFound)

	recordService := NewRecordService(recordsStorage)

	err := recordService.RemoveRecord(ctx, userID, recordID)
	require.ErrorIs(t, err, ErrNoRecords)
}

func TestRemoveRecordDBError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	recordID := int64(52)
	userID := int64(123)

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().RemoveRecord(mock.Anything, mock.Anything, mock.Anything).Return(dbErr)

	recordService := NewRecordService(recordsStorage)

	err := recordService.RemoveRecord(ctx, userID, recordID)
	require.ErrorIs(t, err, dbErr)
	require.ErrorContains(t, err, "failed to remove record")
}

func TestEditRecordSuccess(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	record := &storage.SleepRecord{
		ID:           10,
		UserID:       123,
		FellAsleepAT: time.Date(2026, 11, 11, 23, 00, 0, 0, loc),
		WokeUpAt:     time.Date(2026, 11, 12, 8, 0, 0, 0, loc),
	}

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().EditRecord(mock.Anything, record).Return(nil)

	recordService := NewRecordService(recordsStorage)

	err = recordService.EditRecord(ctx, record)
	require.NoError(t, err)
}

func TestEditRecordNotFound(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	record := &storage.SleepRecord{
		ID:           10,
		UserID:       123,
		FellAsleepAT: time.Date(2026, 11, 11, 23, 00, 0, 0, loc),
		WokeUpAt:     time.Date(2026, 11, 12, 8, 0, 0, 0, loc),
	}

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().EditRecord(mock.Anything, mock.Anything).Return(storage.ErrRecordNotFound)

	recordService := NewRecordService(recordsStorage)

	err = recordService.EditRecord(ctx, record)
	require.ErrorIs(t, err, ErrNoRecords)
}

func TestEditRecordDBError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	record := &storage.SleepRecord{
		ID:           10,
		UserID:       123,
		FellAsleepAT: time.Date(2026, 11, 11, 23, 00, 0, 0, loc),
		WokeUpAt:     time.Date(2026, 11, 12, 8, 0, 0, 0, loc),
	}

	recordsStorage := mocks.NewMockRecordStorage(t)
	ctx := context.Background()

	recordsStorage.EXPECT().EditRecord(mock.Anything, mock.Anything).Return(dbErr)

	recordService := NewRecordService(recordsStorage)

	err = recordService.EditRecord(ctx, record)
	require.ErrorIs(t, err, dbErr)
	require.ErrorContains(t, err, "failed to edit record")
}

func TestSaveRecordsSuccess(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	records := []storage.SleepRecord{
		{
			ID:           10,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 11, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 12, 8, 0, 0, 0, loc),
		},
		{
			ID:           11,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 10, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 11, 8, 0, 0, 0, loc),
		},
		{
			ID:           12,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 9, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 10, 8, 0, 0, 0, loc),
		},
	}

	ctx := context.Background()

	recordsStorage := mocks.NewMockRecordStorage(t)

	recordsStorage.EXPECT().SaveRecords(mock.Anything, records).Return(nil).Once()

	recordService := NewRecordService(recordsStorage)

	err = recordService.SaveRecords(ctx, records)
	require.NoError(t, err)
}

func TestSaveRecordsEmptyRecords(t *testing.T) {
	records := make([]storage.SleepRecord, 0)

	ctx := context.Background()

	recordsStorage := mocks.NewMockRecordStorage(t)

	recordsStorage.EXPECT().SaveRecords(mock.Anything, records).Return(storage.ErrRecordsEmpty)

	recordService := NewRecordService(recordsStorage)

	err := recordService.SaveRecords(ctx, records)
	require.ErrorIs(t, err, ErrEmptyRecords)
}

func TestSaveRecordsDBError(t *testing.T) {
	dbErr := errors.New("expected data base")

	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	records := []storage.SleepRecord{
		{
			ID:           10,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 11, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 12, 8, 0, 0, 0, loc),
		},
		{
			ID:           11,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 10, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 11, 8, 0, 0, 0, loc),
		},
		{
			ID:           12,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 9, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 10, 8, 0, 0, 0, loc),
		},
	}

	ctx := context.Background()

	recordsStorage := mocks.NewMockRecordStorage(t)

	recordsStorage.EXPECT().SaveRecords(mock.Anything, mock.Anything).Return(dbErr)

	recordService := NewRecordService(recordsStorage)

	err = recordService.SaveRecords(ctx, records)
	require.ErrorIs(t, err, dbErr)
	require.ErrorContains(t, err, "failed to save many records")
}

func TestGetLastRecordsSuccess(t *testing.T) {

	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	records := []storage.SleepRecord{
		{
			ID:           10,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 11, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 12, 8, 0, 0, 0, loc),
		},
		{
			ID:           11,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 10, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 11, 8, 0, 0, 0, loc),
		},
		{
			ID:           12,
			UserID:       123,
			FellAsleepAT: time.Date(2026, 11, 9, 23, 00, 0, 0, loc),
			WokeUpAt:     time.Date(2026, 11, 10, 8, 0, 0, 0, loc),
		},
	}

	userID := int64(123)
	limit := 3

	ctx := context.Background()

	recordsStorage := mocks.NewMockRecordStorage(t)

	recordsStorage.EXPECT().GetLastRecords(mock.Anything, userID, limit).Return(records, nil).Once()

	recordService := NewRecordService(recordsStorage)

	got, err := recordService.GetLastRecords(ctx, userID, limit)
	require.NoError(t, err)
	require.NotEmpty(t, got)
	require.Equal(t, records, got)
}

func TestGetLastRecordsEmpty(t *testing.T) {
	records := make([]storage.SleepRecord, 0)

	ctx := context.Background()

	recordsStorage := mocks.NewMockRecordStorage(t)

	recordsStorage.EXPECT().GetLastRecords(mock.Anything, mock.Anything, mock.Anything).Return(records, nil).Once()

	recordService := NewRecordService(recordsStorage)

	got, err := recordService.GetLastRecords(ctx, 123, 10)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestGetLastRecordsDBError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	ctx := context.Background()

	recordsStorage := mocks.NewMockRecordStorage(t)

	recordsStorage.EXPECT().GetLastRecords(mock.Anything, mock.Anything, mock.Anything).Return(nil, dbErr).Once()

	recordService := NewRecordService(recordsStorage)

	got, err := recordService.GetLastRecords(ctx, 123, 10)
	require.Error(t, err, dbErr)
	require.Empty(t, got)

	require.ErrorContains(t, err, "failed to get last records:")
}
