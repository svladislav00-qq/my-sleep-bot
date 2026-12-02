package notification

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/svladilsav00-qq/my-sleep-bot/mocks"
	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

type MockClock struct {
	currentTime time.Time
}

func (m MockClock) Now() time.Time {
	return m.currentTime
}

func TestCreateUserTimeZoneError(t *testing.T) {
	timezoneErr := "failed to check time zone:"

	testUser := storage.User{
		ID:       123,
		TimeZone: "Invalid/Timezone",
	}

	userStorage := mocks.NewMockUserStorage(t)
	reminderStorage := mocks.NewMockReminderStorage(t)

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	ctx := context.Background()

	err := service.CreateUser(ctx, testUser.TimeZone, testUser.ID)
	require.ErrorContains(t, err, timezoneErr)

	userStorage.AssertNotCalled(t, "CreateUser", mock.Anything, mock.Anything, mock.Anything)
}

func TestCreateUserSuccess(t *testing.T) {
	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	userStorage := mocks.NewMockUserStorage(t)
	reminderStorage := mocks.NewMockReminderStorage(t)

	userStorage.EXPECT().CreateUser(mock.Anything, mock.Anything, mock.MatchedBy(func(user *storage.User) bool {
		return user.ID == testUser.ID && user.TimeZone == testUser.TimeZone
	})).Return(nil).Once()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	ctx := context.Background()

	err := service.CreateUser(ctx, testUser.TimeZone, testUser.ID)
	require.NoError(t, err)

}

func TestCreateUserDBError(t *testing.T) {
	dbErr := errors.New("database error")

	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	userStorage := mocks.NewMockUserStorage(t)
	reminderStorage := mocks.NewMockReminderStorage(t)

	userStorage.EXPECT().CreateUser(mock.Anything, mock.Anything, testUser).Return(dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.CreateUser(ctx, testUser.TimeZone, testUser.ID)
	require.ErrorIs(t, err, dbErr)
}

func TestDeleteUserSuccess(t *testing.T) {
	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	userStorage := mocks.NewMockUserStorage(t)
	reminderStorage := mocks.NewMockReminderStorage(t)

	userStorage.EXPECT().DeleteUser(mock.Anything, mock.Anything, testUser.ID).Return(nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.DeleteUser(ctx, testUser.ID)
	require.NoError(t, err)
}

func TestDeleteUserNotFound(t *testing.T) {
	userStorage := mocks.NewMockUserStorage(t)
	reminderStorage := mocks.NewMockReminderStorage(t)

	userStorage.EXPECT().DeleteUser(mock.Anything, mock.Anything, mock.Anything).Return(sql.ErrNoRows).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.DeleteUser(ctx, 123)
	require.EqualError(t, err, "user not found")
}

func TestDeleteUserDBErr(t *testing.T) {
	dbErr := errors.New("expected database error")

	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	userStorage := mocks.NewMockUserStorage(t)
	reminderStorage := mocks.NewMockReminderStorage(t)

	userStorage.EXPECT().DeleteUser(mock.Anything, mock.Anything, testUser.ID).Return(dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.DeleteUser(ctx, testUser.ID)
	require.ErrorIs(t, err, dbErr)
}

func TestGetRemindersSuccess(t *testing.T) {
	testCases := []struct {
		name      string
		reminders []storage.Reminder
		wantCount int
	}{
		{
			name:      "empty array",
			reminders: []storage.Reminder{},
			wantCount: 0,
		},
		{
			name: "single reminder",
			reminders: []storage.Reminder{
				{
					ID:     10,
					UserID: 123,
				},
			},
			wantCount: 1,
		},
		{
			name: "two reminder",
			reminders: []storage.Reminder{
				{
					ID:     10,
					UserID: 123,
				},
				{
					ID:     11,
					UserID: 123,
				},
			},
			wantCount: 2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			userStorage := mocks.NewMockUserStorage(t)
			reminderStorage := mocks.NewMockReminderStorage(t)

			reminderStorage.EXPECT().GetReminders(mock.Anything, mock.Anything, int64(123)).Return(tc.reminders, nil).Once()

			ctx := context.Background()

			service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

			got, err := service.GetReminders(ctx, int64(123))
			require.NoError(t, err)

			if tc.wantCount != len(got) {
				t.Fatalf("expected %d, got %d", tc.wantCount, len(got))
			}

			require.Equal(t, tc.reminders, got)
		})
	}
}

func TestGetRemindersDBError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	userStorage := mocks.NewMockUserStorage(t)
	reminderStorage := mocks.NewMockReminderStorage(t)

	reminderStorage.EXPECT().GetReminders(mock.Anything, mock.Anything, mock.Anything).Return(nil, dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	userID := int64(123)

	got, err := service.GetReminders(ctx, userID)
	require.ErrorIs(t, err, dbErr)

	require.Nil(t, got)
}

func TestReminderIDFromText(t *testing.T) {
	testCases := []struct {
		name      string
		text      string
		reminders []storage.Reminder
		wantErr   bool
		wantIndex int64
	}{
		{
			name: "correct index",
			text: "1",
			reminders: []storage.Reminder{
				{
					ID: 12,
				},
			},
			wantIndex: 12,
		},
		{
			name: "zero in text",
			text: "0",
			reminders: []storage.Reminder{
				{
					ID: 12,
				},
			},
			wantIndex: -1,
			wantErr:   true,
		},
		{
			name: "text more len reminders",
			text: "2",
			reminders: []storage.Reminder{
				{
					ID: 12,
				},
			},
			wantIndex: -1,
			wantErr:   true,
		},
		{
			name: "can't parse text in int",
			text: "invalid text",
			reminders: []storage.Reminder{
				{
					ID: 12,
				},
			},
			wantIndex: -1,
			wantErr:   true,
		},
		{
			name: "get second id",
			text: "2",
			reminders: []storage.Reminder{
				{
					ID: 12,
				},
				{
					ID: 13,
				},
			},
			wantIndex: 13,
		},
		{
			name:      "empty reminders",
			text:      "1",
			reminders: []storage.Reminder{},
			wantIndex: -1,
			wantErr:   true,
		},
		{
			name: "negative int in text",
			text: "-1",
			reminders: []storage.Reminder{
				{
					ID: 12,
				},
			},
			wantIndex: -1,
			wantErr:   true,
		},
		{
			name: "huge int int text",
			text: "999999999999999999999",
			reminders: []storage.Reminder{
				{
					ID: 12,
				},
			},
			wantIndex: -1,
			wantErr:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := reminderIDFromText(tc.text, tc.reminders)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tc.wantIndex, got)
		})
	}
}

func TestDeleteReminderSuccess(t *testing.T) {
	testReminders := []storage.Reminder{
		{
			ID:     10,
			UserID: 123,
		},
		{
			ID:     11,
			UserID: 123,
		},
		{
			ID:     12,
			UserID: 123,
		},
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userID := int64(123)
	reminderID := int64(11)

	reminderStorage.EXPECT().GetReminders(mock.Anything, mock.Anything, userID).Return(testReminders, nil).Once()

	reminderStorage.EXPECT().DeleteReminder(mock.Anything, mock.Anything, userID, reminderID).Return(nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.DeleteReminder(ctx, userID, "2")
	require.NoError(t, err)
}

func TestDeleteReminderGetRemindersError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userID := int64(123)

	reminderStorage.EXPECT().GetReminders(mock.Anything, mock.Anything, mock.Anything).Return(nil, dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.DeleteReminder(ctx, userID, "1")
	require.ErrorIs(t, err, dbErr)
}

func TestDeleteReminderDeleteError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	testReminders := []storage.Reminder{
		{
			ID:     10,
			UserID: 123,
		},
		{
			ID:     11,
			UserID: 123,
		},
		{
			ID:     12,
			UserID: 123,
		},
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userID := int64(123)
	reminderID := int64(11)

	reminderStorage.EXPECT().GetReminders(mock.Anything, mock.Anything, userID).Return(testReminders, nil).Once()

	reminderStorage.EXPECT().DeleteReminder(mock.Anything, mock.Anything, userID, reminderID).Return(dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.DeleteReminder(ctx, userID, "2")
	require.ErrorIs(t, err, dbErr)
}

func TestDeleteReminderIncorrectText(t *testing.T) {
	testReminders := []storage.Reminder{
		{
			ID:     10,
			UserID: 123,
		},
		{
			ID:     11,
			UserID: 123,
		},
		{
			ID:     12,
			UserID: 123,
		},
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userID := int64(123)

	reminderStorage.EXPECT().GetReminders(mock.Anything, mock.Anything, userID).Return(testReminders, nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.DeleteReminder(ctx, userID, "abc")
	require.ErrorContains(t, err, "failed to get reminder ID")

	reminderStorage.AssertNotCalled(t, "DeleteReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestDeleteReminderOutOfRange(t *testing.T) {
	testReminders := []storage.Reminder{
		{
			ID:     10,
			UserID: 123,
		},
		{
			ID:     11,
			UserID: 123,
		},
		{
			ID:     12,
			UserID: 123,
		},
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userID := int64(123)

	reminderStorage.EXPECT().GetReminders(mock.Anything, mock.Anything, userID).Return(testReminders, nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.DeleteReminder(ctx, userID, "4")
	require.ErrorContains(t, err, "failed to get reminder ID")

	reminderStorage.AssertNotCalled(t, "DeleteReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestCompleteReminderNextRunToday(t *testing.T) {
	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	testReminder := &storage.Reminder{
		ID:     10,
		UserID: 123,
		LocalTime: storage.LocalTime{
			Hour:   10,
			Minute: 00,
		},
	}

	clock := newTestClock(t, 2026, time.December, 2, 8, 0)

	expectedTime := time.Date(2026, 12, 2, 10, 0, 0, 0, clock.currentTime.Location())

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, testUser.ID).Return(testUser, nil).Once()

	reminderStorage.EXPECT().GetReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID).Return(*testReminder, nil).Once()

	reminderStorage.EXPECT().
		CompleteReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID, expectedTime).Return(nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, clock)

	err := service.CompleteReminder(ctx, testUser.ID, testReminder.ID)
	require.NoError(t, err)
}

func TestCompleteReminderNextRunTomorrow(t *testing.T) {
	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	testReminder := &storage.Reminder{
		ID:     10,
		UserID: 123,
		LocalTime: storage.LocalTime{
			Hour:   10,
			Minute: 00,
		},

		NextRunAt: time.Now().Add(5 * time.Minute),
	}

	clock := newTestClock(t, 2026, time.December, 2, 8, 0)
	expectedTime := time.Date(2026, 12, 2, 10, 0, 0, 0, clock.currentTime.Location())

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, testUser.ID).Return(testUser, nil).Once()

	reminderStorage.EXPECT().GetReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID).Return(*testReminder, nil).Once()

	reminderStorage.EXPECT().
		CompleteReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID, expectedTime).Return(nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, clock)

	err := service.CompleteReminder(ctx, testUser.ID, testReminder.ID)
	require.NoError(t, err)
}

func TestCompleteReminderGetUserError(t *testing.T) {
	dbErr := errors.New("expected database error")

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, mock.Anything).Return(nil, dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.CompleteReminder(ctx, int64(123), int64(10))
	require.ErrorIs(t, err, dbErr)

	reminderStorage.AssertNotCalled(t, "GetReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestCompleteReminderUserNotFound(t *testing.T) {

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, mock.Anything).Return(nil, sql.ErrNoRows).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.CompleteReminder(ctx, int64(123), int64(10))
	require.ErrorContains(t, err, "failed to get user:")

	reminderStorage.AssertNotCalled(t, "GetReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	reminderStorage.AssertNotCalled(t, "CompleteReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestCompleteReminderIncorrectTimeZone(t *testing.T) {
	testUser := &storage.User{
		ID:       123,
		TimeZone: "Invalid/Timezone",
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, mock.Anything).Return(testUser, nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.CompleteReminder(ctx, testUser.ID, int64(10))
	require.ErrorContains(t, err, "failed to get user location:")

	reminderStorage.AssertNotCalled(t, "GetReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	reminderStorage.AssertNotCalled(t, "CompleteReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestCompleteReminderGetReminderError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, mock.Anything).Return(testUser, nil).Once()

	reminderStorage.EXPECT().GetReminder(mock.Anything, mock.Anything, testUser.ID, mock.Anything).Return(storage.Reminder{}, dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.CompleteReminder(ctx, testUser.ID, int64(10))
	require.ErrorContains(t, err, "failed to get reminder:")

	reminderStorage.AssertNotCalled(t, "CompleteReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestCompleteReminderCompleteReminderError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	testReminder := &storage.Reminder{
		ID:     10,
		UserID: 123,
		LocalTime: storage.LocalTime{
			Hour:   10,
			Minute: 00,
		},

		NextRunAt: time.Now().Add(5 * time.Minute),
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, testUser.ID).Return(testUser, nil).Once()

	reminderStorage.EXPECT().GetReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID).Return(*testReminder, nil).Once()

	reminderStorage.EXPECT().CompleteReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID, mock.Anything).Return(dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.CompleteReminder(ctx, testUser.ID, testReminder.ID)
	require.ErrorIs(t, err, dbErr)
}

func TestGetDueRemindersSuccess(t *testing.T) {
	testReminders := []storage.Reminder{
		{
			ID:     10,
			UserID: 123,
		},
		{
			ID:     11,
			UserID: 456,
		},
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	reminderStorage.EXPECT().GetDueReminders(mock.Anything, mock.Anything).Return(testReminders, nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	got, err := service.GetDueReminders(ctx)
	require.NoError(t, err)

	require.Equal(t, testReminders, got)
}

func TestGetDueRemindersDBError(t *testing.T) {
	dbErr := errors.New("expected database error")

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	reminderStorage.EXPECT().GetDueReminders(mock.Anything, mock.Anything).Return(nil, dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	got, err := service.GetDueReminders(ctx)
	require.ErrorIs(t, err, dbErr)

	require.Nil(t, got)
}

func TestSetReminderEnabledFalseSuccess(t *testing.T) {
	testReminder := &storage.Reminder{
		ID:      10,
		UserID:  123,
		Enabled: true,
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	reminderStorage.EXPECT().SetReminderEnabled(mock.Anything, mock.Anything, false, testReminder.ID, testReminder.UserID).Return(nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.SetReminderEnabled(ctx, testReminder.UserID, testReminder.ID, false)
	require.NoError(t, err)

	userStorage.AssertNotCalled(t, "GetUser", mock.Anything, mock.Anything, mock.Anything)
	reminderStorage.AssertNotCalled(t, "GetReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	reminderStorage.AssertNotCalled(t, "EnableReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSetReminderEnabledFalseDBError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	testReminder := &storage.Reminder{
		ID:      10,
		UserID:  123,
		Enabled: true,
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	reminderStorage.EXPECT().SetReminderEnabled(mock.Anything, mock.Anything, false, testReminder.ID, testReminder.UserID).Return(dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.SetReminderEnabled(ctx, int64(123), int64(10), false)
	require.ErrorIs(t, err, dbErr)
}

func TestSetReminderEnabledTrueNextRunTodaySuccess(t *testing.T) {
	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	testReminder := &storage.Reminder{
		ID:     10,
		UserID: 123,
		LocalTime: storage.LocalTime{
			Hour:   10,
			Minute: 00,
		},
	}

	clock := newTestClock(t, 2026, time.December, 2, 8, 0)
	expectedTime := time.Date(2026, 12, 2, 10, 0, 0, 0, clock.currentTime.Location())

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, testUser.ID).Return(testUser, nil).Once()

	reminderStorage.EXPECT().GetReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID).Return(*testReminder, nil).Once()

	reminderStorage.EXPECT().EnableReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID, expectedTime).Return(nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, clock)

	err := service.SetReminderEnabled(ctx, testUser.ID, testReminder.ID, true)
	require.NoError(t, err)
}

func TestSetReminderEnabledTrueNextRunTomorrowSuccess(t *testing.T) {
	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	testReminder := &storage.Reminder{
		ID:     10,
		UserID: 123,
		LocalTime: storage.LocalTime{
			Hour:   10,
			Minute: 00,
		},
	}

	clock := newTestClock(t, 2026, time.December, 2, 8, 0)
	expectedTime := time.Date(2026, 12, 2, 10, 0, 0, 0, clock.currentTime.Location())

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, testUser.ID).Return(testUser, nil).Once()

	reminderStorage.EXPECT().GetReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID).Return(*testReminder, nil).Once()

	reminderStorage.EXPECT().EnableReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID, expectedTime).Return(nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, clock)

	err := service.SetReminderEnabled(ctx, testUser.ID, testReminder.ID, true)
	require.NoError(t, err)
}

func TestSetReminderEnabledGetUserDatabaseError(t *testing.T) {
	dbErr := errors.New("expected database error")

	userID := int64(123)
	reminderID := int64(10)

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, mock.Anything).Return(nil, dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.SetReminderEnabled(ctx, userID, reminderID, true)
	require.ErrorIs(t, err, dbErr)

	reminderStorage.AssertNotCalled(t, "GetReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	reminderStorage.AssertNotCalled(t, "EnableReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSetReminderEnabledGetUserNotFound(t *testing.T) {
	userID := int64(123)
	reminderID := int64(10)

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, mock.Anything).Return(nil, sql.ErrNoRows).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.SetReminderEnabled(ctx, userID, reminderID, true)
	require.ErrorContains(t, err, "failed to get user data:")

	reminderStorage.AssertNotCalled(t, "GetReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	reminderStorage.AssertNotCalled(t, "EnableReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSetReminderEnabledIncorrectTimeZone(t *testing.T) {
	testUser := &storage.User{
		ID:       123,
		TimeZone: "Fake/Timezone",
	}

	reminderID := int64(10)

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, mock.Anything).Return(testUser, nil).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.SetReminderEnabled(ctx, testUser.ID, reminderID, true)
	require.ErrorContains(t, err, "failed to get user location:")

	reminderStorage.AssertNotCalled(t, "GetReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	reminderStorage.AssertNotCalled(t, "EnableReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSetReminderEnabledGetReminderDatabaseError(t *testing.T) {
	dbErr := errors.New("expected database error")

	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	reminderID := int64(10)

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, testUser.ID).Return(testUser, nil).Once()

	reminderStorage.EXPECT().GetReminder(mock.Anything, mock.Anything, testUser.ID, mock.Anything).Return(storage.Reminder{}, dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.SetReminderEnabled(ctx, testUser.ID, reminderID, true)
	require.ErrorIs(t, err, dbErr)

	reminderStorage.AssertNotCalled(t, "EnableReminder", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSetReminderEnabledEnableReminderDatabaseError(t *testing.T) {
	dbErr := errors.New("expected database error")

	testUser := &storage.User{
		ID:       123,
		TimeZone: "Europe/Moscow",
	}

	testReminder := &storage.Reminder{
		ID:     10,
		UserID: 123,
		LocalTime: storage.LocalTime{
			Hour:   10,
			Minute: 00,
		},
	}

	reminderStorage := mocks.NewMockReminderStorage(t)
	userStorage := mocks.NewMockUserStorage(t)

	userStorage.EXPECT().GetUser(mock.Anything, mock.Anything, testUser.ID).Return(testUser, nil).Once()

	reminderStorage.EXPECT().GetReminder(mock.Anything, mock.Anything, testUser.ID, mock.Anything).Return(*testReminder, nil).Once()

	reminderStorage.EXPECT().EnableReminder(mock.Anything, mock.Anything, testUser.ID, testReminder.ID, mock.Anything).Return(dbErr).Once()

	ctx := context.Background()

	service := NewReminderService(userStorage, reminderStorage, nil, MockClock{})

	err := service.SetReminderEnabled(ctx, testUser.ID, testReminder.ID, true)
	require.ErrorIs(t, err, dbErr)
}

func newTestClock(t *testing.T, year int, month time.Month, day, hour, minute int) MockClock {
	t.Helper()

	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)

	return MockClock{
		currentTime: time.Date(year, month, day, hour, minute, 0, 0, loc),
	}
}
