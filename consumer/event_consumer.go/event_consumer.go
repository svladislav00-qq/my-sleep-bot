package eventconsumer

import (
	"context"
	"log"
	"time"

	"github.com/svladilsav00-qq/my-sleep-bot/events"
)

type Consumer struct {
	fetcher   events.Fetcher
	processor events.Processor
	bathSize  int
}

func New(fetcher events.Fetcher, processor events.Processor, batchSize int) Consumer {
	return Consumer{
		fetcher:   fetcher,
		processor: processor,
		bathSize:  batchSize,
	}
}

func (c Consumer) Start(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		gotEvents, err := c.fetcher.Fetch(ctx, c.bathSize)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			log.Printf("[ERR] consumer: %s", err.Error())

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}

			continue
		}

		if len(gotEvents) == 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
			continue
		}

		if err := c.handleEvents(ctx, gotEvents); err != nil {
			log.Print(err)
		}
	}
}

func (c *Consumer) handleEvents(ctx context.Context, events []events.Event) error {
	for _, event := range events {
		log.Printf("got new event: %s", event.Text)

		if err := c.processor.Process(ctx, event); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			log.Printf("can't handle event: %s", err.Error())

			continue
		}
	}

	return nil
}
