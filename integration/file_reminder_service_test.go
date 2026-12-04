package integration

import (
	"context"
	"log"
	"strings"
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
		UserID: 1,
		LocalTime: storage.LocalTime{
			Hour:   10,
			Minute: 00,
		},
		Enabled: true,
	}

	reminder2 := &storage.Reminder{
		UserID: 1,
		LocalTime: storage.LocalTime{
			Hour:   12,
			Minute: 00,
		},
		Enabled: true,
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

	err = env.ReminderService.UpdateUser(ctx, "Europe/Amsterdam", user.ID)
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

	if reminders[0].LocalTime.Hour != 10 {
		t.Errorf("expected LocalTime 10:00, got %s", reminders[0].LocalTime)
	}

	if reminders[1].LocalTime.Hour != 12 {
		t.Errorf("expected LocalTime 12:00, got %s", reminders[1].LocalTime)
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
		UserID: 1,
		LocalTime: storage.LocalTime{
			Hour:   10,
			Minute: 00,
		},
		Enabled: true,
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

		CREATE TRIGGER reject_reminder_update_trigger
		BEFORE UPDATE ON reminders
		FOR EACH ROW
		EXECUTE FUNCTION reject_reminder_update();
		`

	if _, err := env.DB.Exec(triggerSQL); err != nil {
		t.Fatalf("failed to create trigger: %v", err)
	}

	t.Cleanup(func() {
		if _, err := env.DB.Exec(
			"DROP TRIGGER IF EXISTS reject_reminder_update_trigger ON reminders",
		); err != nil {
			t.Errorf("failed to drop trigger: %v", err)
		}

		if _, err := env.DB.Exec(
			"DROP FUNCTION IF EXISTS reject_reminder_update()",
		); err != nil {
			t.Errorf("failed to drop function: %v", err)
		}
	})

	origReminders, err := env.ReminderDB.GetReminders(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatal(err)
	}

	origNextRun := origReminders[0].NextRunAt

	err = env.ReminderService.UpdateUser(ctx, "Europe/Amsterdam", testUser.ID)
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

	oldTZ := oldUser.TimeZone

	if err := env.ReminderService.UpdateUser(ctx, "Europe/Amsterdam", testUser.ID); err != nil {
		t.Fatalf("failed to change time zone: %v", err)
	}

	updatedUser, err := env.UserDB.GetUser(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatalf("failed to get updated user: %v", err)
	}

	newTZ := updatedUser.TimeZone

	if oldTZ == newTZ {
		t.Fatalf("expected %s, got %s", oldTZ, newTZ)
	}

	reminders, err := env.ReminderDB.GetReminders(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatalf("failed to get reminders: %v", err)
	}

	if len(reminders) != 0 {
		t.Fatalf("expected 0 reminders, got %d", len(reminders))
	}
}

func TestCreteUserSuccess(t *testing.T) {
	env := setupTestEnvironment(t)

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()

		if err := env.UserDB.DeleteUser(cleanupCtx, env.DB, 1); err != nil {
			t.Errorf("failed to delete test user : %v", err)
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

	user, err := env.UserDB.GetUser(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatalf("failed to get user: %v", err)
	}

	if user.TimeZone != testUser.TimeZone {
		t.Fatalf("want %s, got %s", testUser.TimeZone, user.TimeZone)
	}

	if user.ID != testUser.ID {
		t.Fatalf("want %d, got %d", testUser.ID, user.ID)
	}
}

func TestCreateUserError(t *testing.T) {
	env := setupTestEnvironment(t)

	testUser := &storage.User{
		ID:       1,
		TimeZone: "Europe/Moscow",
	}

	triggerSQL := `
		CREATE OR REPLACE FUNCTION reject_user_insert()
		RETURNS TRIGGER AS $$
		BEGIN
    		RAISE EXCEPTION 'simulated database error';
		END;
		$$ LANGUAGE plpgsql;

		CREATE TRIGGER reject_user_insert_trigger
		BEFORE INSERT ON users
		FOR EACH ROW
		EXECUTE FUNCTION reject_user_insert();
		`

	if _, err := env.DB.Exec(triggerSQL); err != nil {
		t.Fatalf("failed to create trigger: %v", err)
	}

	t.Cleanup(func() {
		if _, err := env.DB.Exec(
			"DROP TRIGGER IF EXISTS reject_user_insert_trigger ON users",
		); err != nil {
			t.Errorf("failed to drop trigger: %v", err)
		}

		if _, err := env.DB.Exec(
			"DROP FUNCTION IF EXISTS reject_user_insert()",
		); err != nil {
			t.Errorf("failed to drop function: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := env.UserDB.CreateUser(ctx, env.DB, testUser); err == nil {
		t.Fatal("want error, got nil")
	} else if !strings.Contains(err.Error(), "simulated database error") {
		t.Fatalf("expected simulated database error, got: %v", err)
	}
}

func TestCreateUserDuplicate(t *testing.T) {
	env := setupTestEnvironment(t)

	testUser1 := &storage.User{
		ID:       1,
		TimeZone: "Europe/Moscow",
	}

	testUser2 := &storage.User{
		ID:       1,
		TimeZone: "Europe/Moscow",
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()

		if err := env.UserDB.DeleteUser(cleanupCtx, env.DB, 1); err != nil {
			t.Errorf("failed to delete test user : %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := env.UserDB.CreateUser(ctx, env.DB, testUser1); err != nil {
		t.Fatalf("failed to create first test user: %v", err)
	}

	if err := env.UserDB.CreateUser(ctx, env.DB, testUser2); err == nil {
		t.Fatal("expected err, got nil")
	}

	user, err := env.UserDB.GetUser(ctx, env.DB, 1)
	if err != nil {
		t.Fatalf("failed to get user: %v", err)
	}

	if user.TimeZone != testUser1.TimeZone {
		t.Fatalf("expected timezone %s, got %s", testUser1.TimeZone, user.TimeZone)
	}
}

func TestCreateReminderSuccess(t *testing.T) {
	env := setupTestEnvironment(t)

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()

		if err := env.UserDB.DeleteUser(cleanupCtx, env.DB, 1); err != nil {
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

	text := "10:00"

	if err := env.ReminderService.CreateReminder(ctx, text, testUser.ID); err != nil {
		t.Fatalf("failed to create reminder: %v", err)
	}

	reminders, err := env.ReminderDB.GetReminders(ctx, env.DB, testUser.ID)
	if err != nil {
		t.Fatalf("failed to get reminders: %v", err)
	}

	if len(reminders) != 1 {
		t.Fatalf("expected 1 reminder, got %d", len(reminders))
	}

	for i := range reminders {
		if reminders[i].LocalTime.Hour != 10 || reminders[i].LocalTime.Minute != 00 {
			t.Fatalf("want 10:00, got %s", reminders[i].LocalTime)
		}

		if !reminders[i].NextRunAt.After(time.Now()) {
			t.Fatal("expected next run after current time")
		}
	}

	loc, err := time.LoadLocation(testUser.TimeZone)
	if err != nil {
		t.Fatal(err)
	}

	nextRun := reminders[0].NextRunAt.In(loc)

	if nextRun.Hour() != 10 || nextRun.Minute() != 0 {
		t.Fatalf("expected next run at 10:00, got %s", nextRun.Format("15:04"))
	}
}

func TestParseLocalTime(t *testing.T) {
	testCases := []struct {
		name string
		text string
	}{
		{
			name: "parsing error",
			text: "some invalid:time",
		},
		{
			name: "hour validating error",
			text: "25:00",
		},
		{
			name: "minutes validating error",
			text: "10:67",
		},
		{
			name: "empty text",
			text: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := storage.ParseLocalTime(tc.text)
			if err == nil {
				t.Fatal("expected err, got nil")
			}
		})
	}
}
