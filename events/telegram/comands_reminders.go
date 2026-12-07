package telegram

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/svladilsav00-qq/my-sleep-bot/clients/telegram"
	"github.com/svladilsav00-qq/my-sleep-bot/lib/e"
	"github.com/svladilsav00-qq/my-sleep-bot/notification"
	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

const (
	setReminderCMD    = "/setReminder"
	checkRemindersCMD = "/checkReminders"
	// deleteReminderCMD = "/deleteReminder"
	// enableReminderCMD = "/enableReminder"
)

type PreparingReminder struct {
	userID       int64
	step         string
	mode         string
	localTimeStr string

	timeZone string
}

func (p *Processor) doCmdReminder(ctx context.Context, text string, chatID, userID int64) error {
	text = strings.TrimSpace(text)

	log.Printf("got new command '%s' from user_id = '%d'", text, userID)

	p.mu.Lock()
	pr, isPreparing := p.preparingReminder[userID]
	p.mu.Unlock()

	log.Printf(
		"REMINDER: userID=%d text=%q preparing=%t step=%q",
		userID,
		text,
		isPreparing,
		pr.step,
	)

	if isPreparing && text != setReminderCMD {
		if pr.step == "choose_time_zone" ||
			pr.step == "setup_local_time" ||
			pr.step == "confirm_reminder" {

			return p.setReminder(ctx, chatID, userID, text)
		}
	}

	switch text {
	case setReminderCMD:
		return p.setReminder(ctx, chatID, userID, text)
	default:
		return p.tg.SendMessage(ctx, chatID, msgUnknownCommand)
	}
}

func (p *Processor) setReminder(ctx context.Context, chatID, userID int64, text string) (err error) {
	defer func() { err = e.WrapIfErr("can't do command: save time", err) }()
	if strings.TrimSpace(text) == "/setReminder" {
		user, err := p.reminderService.GetUser(ctx, userID)
		if err != nil {
			log.Printf("GetUser failed: userID=%d err=%+v", userID, err)

			if errors.Is(err, notification.ErrUserNotFound) {
				p.mu.Lock()
				p.preparingReminder[userID] = PreparingReminder{
					userID: userID,
					step:   "choose_time_zone",
					mode:   "create",
				}
				log.Printf("SAVED REMINDER STATE: userID=%d state=%+v",
					userID, p.preparingReminder[userID])
				p.mu.Unlock()

				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Да", CallbackData: "setReminder:ok"},
							{Text: "Нет", CallbackData: "setReminder:no"},
						},
					},
				}

				return p.tg.SendMessageWithButton(ctx, chatID, msgChooseTimezone, keyboard)
			} else {
				return p.tg.SendMessage(ctx, chatID, msgErrorReminder)
			}
		} else {
			p.mu.Lock()
			p.preparingReminder[userID] = PreparingReminder{
				userID:   userID,
				step:     "setup_local_time",
				mode:     "create",
				timeZone: user.TimeZone,
			}
			log.Printf("SAVED REMINDER STATE: userID=%d state=%+v",
				userID, p.preparingReminder[userID])
			p.mu.Unlock()

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Отменить создание уведомления", CallbackData: "setReminder:cancel"},
					},
				},
			}

			return p.tg.SendMessageWithButton(ctx, chatID, msgLocalTime, keyboard)
		}
	}
	p.mu.Lock()
	pr, ok := p.preparingReminder[userID]
	p.mu.Unlock()

	if !ok {
		return p.tg.SendMessage(ctx, chatID, msgErrorReminder)
	}

	if pr.mode != "create" {
		return p.tg.SendMessage(ctx, chatID, msgUnknownCommand)
	}

	switch pr.step {
	case "choose_time_zone":
		switch text {
		case "setReminder:ok":
			pr.timeZone = "Europe/Moscow"
			log.Printf("Creating user: id=%d timezone=%s", userID, pr.timeZone)

			err := p.reminderService.CreateUser(ctx, pr.timeZone, userID)
			if err != nil {
				log.Printf("CreateUser ERROR: %+v", err)
				return p.tg.SendMessage(ctx, chatID, msgErrorReminder)
			}

			log.Printf("CreateUser SUCCESS: userID=%d", userID)

			pr.step = "setup_local_time"
			p.setPreparingReminder(userID, pr)

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Отменить создание уведомления", CallbackData: "setReminder:cancel"},
					},
				},
			}

			log.Printf("Reminder state updated: userID=%d step=%s", userID, pr.step)

			return p.tg.SendMessageWithButton(ctx, chatID, msgLocalTime, keyboard)

		case "setReminder:no":
			pr.timeZone = "Europe/Moscow"
			log.Printf("Creating user: id=%d timezone=%s", userID, pr.timeZone)

			err := p.reminderService.CreateUser(ctx, pr.timeZone, userID)
			if err != nil {
				log.Printf("CreateUser ERROR: %+v", err)
				return p.tg.SendMessage(ctx, chatID, msgErrorReminder)
			}

			log.Printf("CreateUser SUCCESS: userID=%d", userID)

			pr.step = "setup_local_time"

			p.setPreparingReminder(userID, pr)

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Отменить создание уведомления", CallbackData: "setReminder:cancel"},
					},
				},
			}

			log.Printf("Reminder state updated: userID=%d step=%s", userID, pr.step)

			return p.tg.SendMessageWithButton(ctx, chatID, msgOnlyMoscow, keyboard)

		default:
			return p.tg.SendMessage(ctx, chatID, "Выбери действие кнопкой выше")

		}

	case "setup_local_time":
		if text == "setReminder:cancel" {
			p.mu.Lock()
			delete(p.preparingReminder, userID)
			p.mu.Unlock()

			return p.tg.SendMessage(ctx, chatID, msgCancelReminder)
		}

		_, err := storage.ParseLocalTime(text)
		if err != nil {
			return p.tg.SendMessage(ctx, chatID, msgInvalidTime)
		}

		pr.localTimeStr = text
		pr.step = "confirm_reminder"

		p.setPreparingReminder(userID, pr)

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Да", CallbackData: "setReminder:ok"},
					{Text: "Нет", CallbackData: "setReminder:no"},
				},
			},
		}

		summary := "Буду напоминать в " + pr.localTimeStr + "\nВсё верно?"

		return p.tg.SendMessageWithButton(ctx, chatID, summary, keyboard)

	case "confirm_reminder":
		if text == "setReminder:no" {
			p.mu.Lock()
			delete(p.preparingReminder, userID)
			p.mu.Unlock()

			return p.tg.SendMessage(ctx, chatID, msgCancelReminder)
		}

		if text != "setReminder:ok" {
			return p.tg.SendMessage(ctx, chatID, "Выбери кнопку выше")
		}

		err := p.reminderService.CreateReminder(ctx, pr.localTimeStr, userID)

		if err != nil {
			return p.tg.SendMessage(ctx, chatID, msgErrorSaveReminder)
		}

		localTime := pr.localTimeStr

		p.mu.Lock()
		delete(p.preparingReminder, userID)
		p.mu.Unlock()

		summary := "Сохранил напоминание ✅\nБуду напоминать каждый день в " + localTime

		return p.tg.SendMessage(ctx, chatID, summary)

	default:
		return p.tg.SendMessage(ctx, chatID, msgUnknownCommand)
	}

}

func (p *Processor) setPreparingReminder(userID int64, pr PreparingReminder) {
	p.mu.Lock()
	p.preparingReminder[userID] = pr
	p.mu.Unlock()
}
