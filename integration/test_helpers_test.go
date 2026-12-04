package integration

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/svladilsav00-qq/my-sleep-bot/notification"
	"github.com/svladilsav00-qq/my-sleep-bot/storage/postgres"
)

type testEnvironment struct {
	DB              *sql.DB
	UserDB          *postgres.UserRepository
	ReminderDB      *postgres.ReminderRepository
	ReminderService *notification.ReminderService
}

func setupTestEnvironment(t *testing.T) *testEnvironment {
	t.Helper()

	if err := godotenv.Load("../.env"); err != nil {
		t.Fatalf("failed to load .env: %v", err)
	}

	dsn := os.Getenv("DATABASE_TEST_LOCAL")
	if dsn == "" {
		t.Fatal("DATABASE_TEST_LOCAL is not set")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("can't open database: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Fatalf("can't connect to database: %v", err)
	}

	userRepo := postgres.NewUserRepo()
	reminderRepo := postgres.NewReminderRepo()
	reminderService := notification.NewReminderService(userRepo, reminderRepo, db, notification.RealClock{})

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close database: %v", err)
		}
	})

	return &testEnvironment{
		DB:              db,
		UserDB:          userRepo,
		ReminderDB:      reminderRepo,
		ReminderService: reminderService,
	}
}
