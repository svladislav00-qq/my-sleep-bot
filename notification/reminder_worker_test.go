package notification

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	mocks "github.com/svladilsav00-qq/my-sleep-bot/mocks"
	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

func TestProcessDueRemindersNilArray(t *testing.T) {
	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	worker := NewReminderWorker(reminderMock, telegramMock)

	reminderMock.EXPECT().GetDueReminders(mock.Anything).Return([]storage.Reminder{}, nil).Once()

	ctx := context.Background()

	err := worker.ProcessDueReminders(ctx)
	require.NoError(t, err)
}

func TestProcessDueRemindersSuccess(t *testing.T) {
	testDueReminders := []storage.Reminder{
		{
			ID:     10,
			UserID: 123,
		},
	}

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	ctx := context.Background()

	reminderMock.EXPECT().GetDueReminders(mock.Anything).Return(testDueReminders, nil).Once()
	telegramMock.EXPECT().SendMessage(ctx, int64(123), "Не забудь добавить время").Return(nil).Once()

	for _, dueReminder := range testDueReminders {

		reminderMock.EXPECT().CompleteReminder(ctx, dueReminder.UserID, dueReminder.ID).Return(nil).Once()
	}

	worker := NewReminderWorker(reminderMock, telegramMock)

	err := worker.ProcessDueReminders(ctx)
	require.NoError(t, err)
}

func TestProcessDueRemindersAPIError(t *testing.T) {
	telegramAPIError := errors.New("new telegram API error")

	testDueReminders := []storage.Reminder{
		{
			ID:     10,
			UserID: 123,
		},
	}

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	ctx := context.Background()

	reminderMock.EXPECT().GetDueReminders(mock.Anything).Return(testDueReminders, nil).Once()
	telegramMock.EXPECT().SendMessage(ctx, int64(123), "Не забудь добавить время").Return(telegramAPIError).Once()

	worker := NewReminderWorker(reminderMock, telegramMock)

	reminderMock.AssertNotCalled(t, "CompleteReminder", mock.Anything, int64(123), int64(10))

	err := worker.ProcessDueReminders(ctx)
	require.NoError(t, err)

}

func TestProcessDueRemindersDBError(t *testing.T) {
	dbErr := errors.New("expected database error")

	testDueReminders := []storage.Reminder{
		{
			ID:     10,
			UserID: 123,
		},
	}

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	ctx := context.Background()

	reminderMock.EXPECT().GetDueReminders(mock.Anything).Return(testDueReminders, nil).Once()
	telegramMock.EXPECT().SendMessage(ctx, int64(123), "Не забудь добавить время").Return(nil).Once()

	for _, dueReminder := range testDueReminders {
		reminderMock.EXPECT().CompleteReminder(ctx, dueReminder.UserID, dueReminder.ID).Return(dbErr).Once()
	}

	worker := NewReminderWorker(reminderMock, telegramMock)

	err := worker.ProcessDueReminders(ctx)
	require.NoError(t, err)
}

func TestProcessDueReminder(t *testing.T) {
	apiErr := errors.New("expected telegram api error")
	reminders := []storage.Reminder{
		{ID: 10, UserID: 123},
		{ID: 11, UserID: 456},
		{ID: 12, UserID: 789},
	}

	ctx := context.Background()

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	reminderMock.EXPECT().GetDueReminders(ctx).Return(reminders, nil).Once()

	telegramMock.EXPECT().SendMessage(mock.Anything, int64(reminders[0].UserID), "Не забудь добавить время").Return(nil).Once()
	telegramMock.EXPECT().SendMessage(mock.Anything, int64(reminders[1].UserID), "Не забудь добавить время").Return(apiErr).Once()
	telegramMock.EXPECT().SendMessage(mock.Anything, int64(reminders[2].UserID), "Не забудь добавить время").Return(nil).Once()

	reminderMock.EXPECT().CompleteReminder(mock.Anything, int64(reminders[0].UserID), int64(reminders[0].ID)).Return(nil).Once()
	reminderMock.EXPECT().CompleteReminder(mock.Anything, int64(reminders[2].UserID), int64(reminders[2].ID)).Return(nil).Once()

	worker := NewReminderWorker(reminderMock, telegramMock)

	err := worker.ProcessDueReminders(ctx)
	require.NoError(t, err)
}

func TestProcessDueRemindersDBErrGetReminders(t *testing.T) {
	dbErr := errors.New("expected data base error")

	ctx := context.Background()

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	reminderMock.EXPECT().GetDueReminders(mock.Anything).Return(nil, dbErr).Once()

	worker := NewReminderWorker(reminderMock, telegramMock)

	err := worker.ProcessDueReminders(ctx)
	require.Error(t, err, dbErr)
}
