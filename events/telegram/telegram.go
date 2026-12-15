package telegram

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/svladilsav00-qq/my-sleep-bot/clients/telegram"
	"github.com/svladilsav00-qq/my-sleep-bot/events"
	"github.com/svladilsav00-qq/my-sleep-bot/lib/e"
	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

type ReminderService interface {
	CreateUser(ctx context.Context, timeZone string, userID int64) error
	GetUser(ctx context.Context, userID int64) (*storage.User, error)
	CreateReminder(ctx context.Context, text string, userID int64) error
}

type RecordService interface {
	SaveRecord(ctx context.Context, record *storage.SleepRecord) error
	SaveRecords(ctx context.Context, records []storage.SleepRecord) error
	GetRecords(ctx context.Context, userID int64, from, to time.Time) ([]storage.SleepRecord, error)
	RemoveRecord(ctx context.Context, userID, recordID int64) error
	EditRecord(ctx context.Context, record *storage.SleepRecord) error
	GetLastRecords(ctx context.Context, userID int64, limit int) ([]storage.SleepRecord, error)
	GetAllRecords(ctx context.Context, userID int64) ([]storage.SleepRecord, error)
}

type Processor struct {
	tg              *telegram.Client
	offset          int
	recordService   RecordService
	reminderService ReminderService

	PreparingCheck    map[int64]PreparingCheck
	preparingReminder map[int64]PreparingReminder
	preparingRecord   map[int64]PreparingRecord
	preparingStat     map[int64]PreparingStat
	mu                sync.Mutex
}

type Meta struct {
	ChatID int64
	UserID int64
}

var (
	ErrUnknownEventType = errors.New("unknown event type")
	ErrUnknownMetaType  = errors.New("unknown meta type")
)

func New(client *telegram.Client, recordService RecordService, reminderService ReminderService) *Processor {
	return &Processor{
		tg:                client,
		recordService:     recordService,
		PreparingCheck:    make(map[int64]PreparingCheck),
		preparingRecord:   make(map[int64]PreparingRecord),
		preparingStat:     make(map[int64]PreparingStat),
		preparingReminder: make(map[int64]PreparingReminder),
		reminderService:   reminderService,
	}
}

func (p *Processor) Fetch(ctx context.Context, limit int) ([]events.Event, error) {
	updates, err := p.tg.Updates(ctx, p.offset, limit)
	if err != nil {
		return nil, e.Wrap("can't get events", err)
	}

	if len(updates) == 0 {
		return nil, nil
	}

	res := make([]events.Event, 0, len(updates))

	for _, u := range updates {
		res = append(res, event(u))
	}

	p.offset = updates[len(updates)-1].ID + 1

	return res, nil
}

func (p *Processor) Process(ctx context.Context, event events.Event) error {
	switch event.Type {
	case events.Message:
		return p.processMessage(ctx, event)
	case events.Callback:
		return p.processCallback(ctx, event)
	default:
		return e.Wrap("can't process message", ErrUnknownEventType)
	}
}

func (p *Processor) processMessage(ctx context.Context, event events.Event) error {
	meta, err := meta(event)
	if err != nil {
		return e.Wrap("can't process message", err)
	}

	text := strings.TrimSpace(event.Text)

	p.mu.Lock()
	_, isPreparingReminder := p.preparingReminder[meta.UserID]
	p.mu.Unlock()

	switch {
	case text == setReminderCMD:
		return p.doCmdReminder(ctx, text, meta.ChatID, meta.UserID)

	case strings.HasPrefix(text, "/"):
		return p.doCmd(ctx, text, meta.ChatID, meta.UserID)

	case isPreparingReminder:
		return p.doCmdReminder(ctx, text, meta.ChatID, meta.UserID)

	default:
		return p.doCmd(ctx, text, meta.ChatID, meta.UserID)
	}
}

func meta(event events.Event) (Meta, error) {
	res, ok := event.Meta.(Meta)
	if !ok {
		return Meta{}, e.Wrap("can't get meta", ErrUnknownMetaType)
	}

	return res, nil
}

func event(upd telegram.Update) events.Event {
	if callback := upd.CallBackQuery; callback != nil {
		if callback.Message == nil {
			return events.Event{Type: events.Unknown}
		}

		return events.Event{
			Type: events.Callback,
			Text: callback.Data,
			Meta: Meta{
				ChatID: int64(callback.Message.Chat.ID),
				UserID: int64(callback.From.ID),
			},
		}
	}

	if message := upd.Message; message != nil {
		return events.Event{
			Type: events.Message,
			Text: message.Text,
			Meta: Meta{
				ChatID: int64(message.Chat.ID),
				UserID: int64(message.From.ID),
			},
		}
	}

	return events.Event{Type: events.Unknown}
}

func fetchType(upd telegram.Update) events.Type {
	if upd.Message == nil {
		return events.Unknown
	}

	return events.Message
}

func fetchText(upd telegram.Update) string {
	if upd.Message == nil {
		return ""
	}

	return upd.Message.Text
}

func (p *Processor) processCallback(ctx context.Context, event events.Event) error {
	meta, err := meta(event)
	if err != nil {
		return e.Wrap("can't process callback", err)
	}

	if strings.HasPrefix(event.Text, "setReminder:") {
		return p.doCmdReminder(ctx, event.Text, meta.ChatID, meta.UserID)
	}

	return p.doCmd(ctx, event.Text, meta.ChatID, meta.UserID)
}
