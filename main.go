package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pressly/goose"
	tgClient "github.com/svladilsav00-qq/my-sleep-bot/clients/telegram"
	eventconsumer "github.com/svladilsav00-qq/my-sleep-bot/consumer/event_consumer.go"
	"github.com/svladilsav00-qq/my-sleep-bot/events/telegram"
	"github.com/svladilsav00-qq/my-sleep-bot/notification"
	"github.com/svladilsav00-qq/my-sleep-bot/records"
	"github.com/svladilsav00-qq/my-sleep-bot/storage/postgres"
)

const (
	tgBotHost = "api.telegram.org"
	batchSize = 100
)

func main() {
	dbURL := os.Getenv("DATABASE_URL") // для локльного подключения без докера запусти с DATABASE_URL_LOCAL
	if dbURL == "" {
		log.Fatal("no db dsn")
	}

	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_TOKEN not set")
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	s, err := postgres.NewRecordRepo(dbURL)
	if err != nil {
		log.Fatal("can't connect to storage: ", err)
	}
	defer s.DB().Close()

	telegramClient := tgClient.New(tgBotHost, token)

	db := s.DB()

	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatal("failed to run migrations: ", err)
	}

	userRepo := postgres.NewUserRepo()
	reminderRepo := postgres.NewReminderRepo()

	reminderService := notification.NewReminderService(userRepo, reminderRepo, db, notification.RealClock{})
	recordService := records.NewRecordService(s)

	eventsProcessor := telegram.New(
		telegramClient,
		recordService,
		reminderService,
	)

	log.Printf("service started")

	worker := notification.NewReminderWorker(reminderService, telegramClient)
	consumer := eventconsumer.New(eventsProcessor, eventsProcessor, batchSize)
	scheduler := notification.NewReminderScheduler(worker, 15*time.Second)

	schedulerErr := make(chan error, 1)
	consumerErr := make(chan error, 1)
	go func() {
		schedulerErr <- scheduler.Run(ctx)
	}()

	go func() {
		consumerErr <- consumer.Start(ctx)
	}()

	select {
	case err := <-schedulerErr:
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("worker stopped: %v", err)
		}
	case err := <-consumerErr:
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("consumer stopped: %v", err)
		}
	case <-ctx.Done():
		log.Println("shutdown signal received")
	}

	stop()

	<-schedulerErr
	<-consumerErr

}
