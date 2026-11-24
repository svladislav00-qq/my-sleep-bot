package integration

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

func TestSetupEnvironment(t *testing.T) {
	env := setupTestEnvironment(t)

	if env.ReminderDB == nil {
		t.Fatal("database can't be nil")
	}

	if env.UserDB == nil {
		t.Fatal("database can't be nil")
	}

	if env.ReminderService == nil {
		t.Fatal("reminder service can't be nil")
	}

	_ = env
}

func TestUpdateReminderSuccess(t *testing.T) {
	env := setupTestEnvironment(t)

	t.Cleanup(func() {
		cleanupCTX, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()

		if err := env.UserDB.DeleteUser(cleanupCTX, env.DB, 1); err != nil {
			t.Errorf("failed to delete test user: %v", err)
		}
	})

	user := &storage.User{
		ID:       1,
		TimeZone: "Europe/Moscow",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := env.UserDB.CreateUser(ctx, env.DB, user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	reminder1 := &storage.Reminder{
		UserID:    1,
		LocalTime: makeLocalTime(10, 0),
		Enabled:   true,
	}

	reminder2 := &storage.Reminder{
		UserID:    1,
		LocalTime: makeLocalTime(12, 0),
		Enabled:   true,
	}

	if err := env.ReminderDB.CreateReminder(ctx, env.DB, reminder1); err != nil {
		t.Fatalf("failed to save first reminder: %v", err)
	}

	if err := env.ReminderDB.CreateReminder(ctx, env.DB, reminder2); err != nil {
		t.Fatalf("failed to save first reminder: %v", err)
	}

	oldReminders, err := env.ReminderDB.GetReminders(ctx, env.DB, user.ID)
	if err != nil {
		t.Fatalf("failed to get old reminders: %v", err)
	}

	for _, oldReminder := range oldReminders {
		log.Print("old nextRunAt: ", oldReminder.NextRunAt)
	}

	err = env.ReminderService.UpdateReminder(ctx, "Europe/Amsterdam", user.ID)
	if err != nil {
		t.Fatalf("failed to update reminder: %v", err)
	}

	updatedUser, err := env.UserDB.GetUser(ctx, env.DB, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updatedUser.TimeZone != "Europe/Amsterdam" {
		t.Errorf("expected Europe/Amsterdam, got %s", updatedUser.TimeZone)
	}

	reminders, err := env.ReminderDB.GetReminders(ctx, env.DB, user.ID)
	if err != nil {
		t.Fatalf("failed to get reminders")
	}

	if len(reminders) != 2 {
		t.Fatalf("expected 2 reminders, got %d", len(reminders))
	}

	loc, err := time.LoadLocation("Europe/Amsterdam")
	if err != nil {
		t.Fatal(err)
	}

	if reminders[0].LocalTime.Hour() != 10 {
		t.Errorf("expected LocalTime 10:00, got %s", reminders[0].LocalTime.Format("15:04"))
	}

	if reminders[1].LocalTime.Hour() != 12 {
		t.Errorf("expected LocalTime 12:00, got %s", reminders[1].LocalTime.Format("15:04"))
	}

	nextRun := reminders[0].NextRunAt.In(loc)

	if nextRun.Hour() != 10 || nextRun.Minute() != 0 {
		t.Errorf("expected 10:00, got %s", nextRun.Format("15:04"))
	}

	log.Print("New next run at: ", nextRun)

	nextRun = reminders[1].NextRunAt.In(loc)
	if nextRun.Hour() != 12 || nextRun.Minute() != 0 {
		t.Errorf("expected 10:00, got %s", nextRun.Format("15:04"))
	}

	log.Print("New next run at: ", nextRun)
}

func TestUpdateReminderTransactionError(t *testing.T) {
	env := setupTestEnvironment(t)

	t.Cleanup(func() {
		cleanupCTX, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()

		if err := env.UserDB.DeleteUser(cleanupCTX, env.DB, 1); err != nil {
			t.Errorf("failed to delete test user: %v", err)
		}
	})

	testUser := &storage.User{
		ID:       1,
		TimeZone: "Europe/Moscow",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := env.UserDB.CreateUser(ctx, env.DB, testUser); err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	reminder1 := &storage.Reminder{
		UserID:    1,
		LocalTime: makeLocalTime(10, 0),
		Enabled:   true,
	}

	if err := env.ReminderDB.CreateReminder(ctx, env.DB, reminder1); err != nil {
		t.Fatalf("failed to save reminder: %v", err)
	}

	triggerSQL := `
		CREATE OR REPLACE FUNCTION reject_reminder_update()
		RETURNS TRIGGER AS $$
		BEGIN
    		RAISE EXCEPTION 'simulated database error';
		END;
		$$ LANGUAGE plpgsql;

		CREATE TRIGGER reject_file_insert_trigger
		BEFORE UPDATE ON reminders
		FOR EACH ROW
		EXECUTE FUNCTION reject_file_insert();
		`

	if _, err := env.DB.Exec(triggerSQL); err != nil {
		t.Fatalf("failed to create trigger: %v", err)
	}

	t.Cleanup(func() {
		if _, err := env.DB.Exec(
			"DROP TRIGGER IF EXISTS reject_file_insert_trigger ON reminders",
		); err != nil {
			t.Errorf("failed to drop trigger: %v", err)
		}

		if _, err := env.DB.Exec(
			"DROP FUNCTION IF EXISTS reject_file_insert()",
		); err != nil {
			t.Errorf("failed to drop function: %v", err)
		}
	})

	origReminders, err := env.ReminderDB.GetReminders(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatal(err)
	}

	origNextRun := origReminders[0].NextRunAt

	err = env.ReminderService.UpdateReminder(ctx, "Europe/Amsterdam", testUser.ID)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	updatedUser, err := env.UserDB.GetUser(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updatedUser.TimeZone != "Europe/Moscow" {
		t.Errorf("expected Europe/Moscow after rollback, got %s", updatedUser.TimeZone)
	}

	updatedReminders, err := env.ReminderDB.GetReminders(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatalf("failed to get updated reminders: %v", err)
	}

	if !updatedReminders[0].NextRunAt.Equal(origNextRun) {
		t.Error("NextRunAt changed despite rollback")
	}
}

func TestUpdateReminderWithoutReminder(t *testing.T) {
	env := setupTestEnvironment(t)

	t.Cleanup(func() {
		cleanupCTX, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()

		if err := env.UserDB.DeleteUser(cleanupCTX, env.DB, 1); err != nil {
			t.Errorf("failed to delete test user: %v", err)
		}
	})

	testUser := &storage.User{
		ID:       1,
		TimeZone: "Europe/Moscow",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := env.UserDB.CreateUser(ctx, env.DB, testUser); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	oldUser, err := env.UserDB.GetUser(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatalf("failed to get user: %v", err)
	}

	oltTZ := oldUser.TimeZone

	if err := env.ReminderService.UpdateReminder(ctx, "Europe/Amsterdam", testUser.ID); err != nil {
		t.Fatalf("failed to change time zone: %v", err)
	}

	updatedUser, err := env.UserDB.GetUser(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatalf("failed to get updated user: %v", err)
	}

	newTZ := updatedUser.TimeZone

	if oltTZ == newTZ {
		t.Fatalf("expected %s, got %s", oltTZ, newTZ)
	}

	reminders, err := env.ReminderDB.GetReminders(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatalf("failed to get reminders: %v", err)
	}

	if len(reminders) != 0 {
		t.Fatalf("expected 0 reminders, got %d", len(reminders))
	}
}

func makeLocalTime(hour, minute int) time.Time {
	return time.Date(0, 1, 1, hour, minute, 0, 0, time.UTC)
}
