package notification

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

func TestRunCanceledCtx(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	cancel()

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	worker := NewReminderWorker(reminderMock, telegramMock)

	scheduler := NewReminderScheduler(worker, 10*time.Millisecond)

	err := scheduler.Run(ctx)
	require.ErrorIs(t, err, context.Canceled)

	reminderMock.AssertNotCalled(t, "GetDueReminders", mock.Anything)
}

func TestRunSingleCall(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	called := make(chan struct{}, 1)

	reminderMock.EXPECT().GetDueReminders(mock.Anything).
		Return([]storage.Reminder{}, nil).
		Once().
		Run(func(args mock.Arguments) {
			called <- struct{}{}
		})

	worker := NewReminderWorker(reminderMock, telegramMock)
	scheduler := NewReminderScheduler(worker, 10*time.Millisecond)
	done := make(chan error, 1)

	go func() {
		done <- scheduler.Run(ctx)
	}()

	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("Get due reminders was not called")
	}

	cancel()

	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}

func TestRunError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	called := make(chan struct{}, 1)

	reminderMock.EXPECT().GetDueReminders(mock.Anything).
		Return(nil, dbErr).
		Twice().
		Run(func(args mock.Arguments) {
			called <- struct{}{}
		})

	worker := NewReminderWorker(reminderMock, telegramMock)

	scheduler := NewReminderScheduler(worker, 10*time.Millisecond)

	done := make(chan error, 1)

	go func() {
		done <- scheduler.Run(ctx)
	}()

	for range 2 {
		select {
		case <-called:
		case <-time.After(time.Second):
			t.Fatal("Get due reminders was not called")
		}
	}

	cancel()

	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}

func TestRunAfterError(t *testing.T) {
	dbErr := errors.New("expected data base error")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	called := make(chan struct{}, 2)

	firstCall := reminderMock.EXPECT().GetDueReminders(mock.Anything).Return(nil, dbErr).Once().Run(func(args mock.Arguments) {
		called <- struct{}{}
	})

	reminderMock.EXPECT().GetDueReminders(mock.Anything).Return([]storage.Reminder{}, nil).Once().Run(func(args mock.Arguments) {
		called <- struct{}{}
	}).NotBefore(firstCall)

	worker := NewReminderWorker(reminderMock, telegramMock)

	scheduler := NewReminderScheduler(worker, 100*time.Millisecond)

	done := make(chan error, 1)

	go func() {
		done <- scheduler.Run(ctx)
	}()

	for range 2 {
		select {
		case <-called:
		case <-time.After(time.Second):
			t.Fatal("Get due reminders was not called")
		}
	}

	cancel()

	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}

func TestRunCancelDuringProcessing(t *testing.T) {
	dbErr := errors.New("expected data base error")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reminderMock := mocks.NewMockReminderService(t)
	telegramMock := mocks.NewMockTelegramSender(t)

	reminderMock.EXPECT().GetDueReminders(mock.Anything).Return(nil, dbErr).Once().Run(func(args mock.Arguments) {
		cancel()
	})

	worker := NewReminderWorker(reminderMock, telegramMock)

	scheduler := NewReminderScheduler(worker, 100*time.Millisecond)

	err := scheduler.Run(ctx)
	require.ErrorIs(t, err, context.Canceled)
}
