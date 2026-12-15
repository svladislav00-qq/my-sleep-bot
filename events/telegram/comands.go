package telegram

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/svladilsav00-qq/my-sleep-bot/clients/telegram"
	"github.com/svladilsav00-qq/my-sleep-bot/lib/e"
	"github.com/svladilsav00-qq/my-sleep-bot/storage"
)

const (
	addTimeCmd      = "/addtime"
	addManyCmd      = "/addmany"
	addSimplyCMD    = "/addsimply"
	HelpCmd         = "/help"
	StartCmd        = "/start"
	InfoCmd         = "/info"
	StatCmd         = "/stat"
	RecordInfoCMD   = "/recordInfo"
	reminderInfoCMD = "/reminderInfo"
	checkRecordsCMD = "/checkrecords"
)

type PreparingRecord struct {
	userID int64
	step   string
	mode   string

	sleepTime time.Time
	wakeTime  time.Time

	daySleep string
	dayWake  string

	proposedSleepTime time.Time
	proposedWakeTime  time.Time

	records []manyTime
}

type manyTime struct {
	sleepTime time.Time
	wakeTime  time.Time
}

type PreparingStat struct {
	userID int64
	step   string
}

type PreparingCheck struct {
	userID  int64
	step    string
	records []storage.SleepRecord

	limit int
	all   bool

	editRecord    storage.SleepRecord
	pendingRecord storage.SleepRecord
}

const layout = "02.01.2006 15:04"

var userLocation = time.FixedZone("MSK", 3*60*60)

var rusMonth = [...]string{
	"января", "февраля", "марта", "апреля",
	"мая", "июня", "июля", "августа",
	"сентября", "октября", "ноября", "декабря",
}

func (p *Processor) doCmd(ctx context.Context, text string, chatID int64, userID int64) error {
	text = strings.TrimSpace(text)

	log.Printf("got new command '%s' from user_id = '%d'", text, userID)

	p.mu.Lock()
	pr, isPreparing := p.preparingRecord[userID]
	_, isPreparingStat := p.preparingStat[userID]
	_, isPreparingCheck := p.PreparingCheck[userID]
	p.mu.Unlock()

	if text == checkRecordsCMD || isPreparingCheck {
		return p.checkRecords(ctx, chatID, userID, text)
	}

	if isPreparing && text != addTimeCmd {
		if pr.step == "sleep_time_simply" ||
			pr.step == "sleep_time_all_simply" ||
			pr.step == "wake_time_simply" ||
			pr.step == "wake_time_all_simply" ||
			pr.step == "confirm_simply" {
			return p.addSimply(ctx, chatID, userID, text)
		}

		if pr.step == "add_times" || pr.step == "confirm_many" {
			return p.addMany(ctx, chatID, userID, text)
		}
		return p.addTime(ctx, chatID, userID, text)
	}

	if isPreparingStat && text != StatCmd {
		return p.stat(ctx, userID, chatID, text)
	}

	switch text {
	case addTimeCmd:
		return p.addTime(ctx, chatID, userID, text)
	case addManyCmd:
		return p.addMany(ctx, chatID, userID, text)
	case addSimplyCMD:
		return p.addSimply(ctx, chatID, userID, text)
	case StatCmd:
		return p.stat(ctx, userID, chatID, text)
	case InfoCmd:
		return p.sendInfo(ctx, chatID)
	case StartCmd:
		return p.sendHello(ctx, chatID)
	case HelpCmd:
		return p.sendHelp(ctx, chatID)
	case RecordInfoCMD:
		return p.sendRecordInfo(ctx, chatID)
	case reminderInfoCMD:
		return p.sendReminderInfo(ctx, chatID)
	default:
		return p.tg.SendMessage(ctx, chatID, msgUnknownCommand)
	}
}

func (p *Processor) addTime(ctx context.Context, chatID int64, userID int64, text string) (err error) {
	defer func() { err = e.WrapIfErr("can't do command: save time", err) }()

	if strings.TrimSpace(text) == "/addtime" {
		p.mu.Lock()
		p.preparingRecord[userID] = PreparingRecord{
			userID: userID,
			step:   "sleep_time",
			mode:   "create",
		}
		p.mu.Unlock()

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Отменить запись", CallbackData: "addtime:cancel"},
				},
			},
		}

		return p.tg.SendMessageWithButton(ctx, chatID, msgFellSleep, keyboard)
	}

	p.mu.Lock()
	pr, ok := p.preparingRecord[userID]
	p.mu.Unlock()

	if !ok {
		return p.tg.SendMessage(ctx, chatID, msgAddErr)
	}

	switch pr.step {
	case "sleep_time":
		return p.handleSleepTime(ctx, chatID, userID, text, pr)
	case "wake_time":
		return p.handleWakeTime(ctx, chatID, userID, text, pr)
	case "confirm":
		return p.handleConfirm(ctx, chatID, userID, text, pr)
	case "edit":
		return p.handleEdit(ctx, chatID, userID, text, pr)
	case "choose_edit":
		return p.handleChoseEdit(ctx, chatID, userID, text, pr)
	default:
		log.Printf("addTime: unexpected mode=%q step=%q input=%q",
			pr.mode, pr.step, text)

		return p.tg.SendMessage(ctx, chatID, msgWrongTime)
	}
}

func (p *Processor) handleSleepTime(ctx context.Context, chatID, userID int64, text string, pr PreparingRecord) error {
	if pr.mode == "edit" {
		if text == "addtime:cancelEdit" {
			pr.step = "confirm"

			p.setPreparing(userID, pr)

			return p.showConfirmation(ctx, chatID, pr.sleepTime, pr.wakeTime)
		}

		if text == "addtime:cancel" {
			p.mu.Lock()
			delete(p.preparingRecord, userID)
			p.mu.Unlock()

			return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
		}

		sleepTime, errorMessage := parseUserTime(text)
		if errorMessage != "" {
			return p.tg.SendMessage(ctx, chatID, errorMessage)
		}

		pr.sleepTime = sleepTime
		pr.step = "confirm"

		p.setPreparing(userID, pr)

		return p.showConfirmation(ctx, chatID, pr.sleepTime, pr.wakeTime)
	}

	if pr.mode == "editBoth" {
		if text == "addtime:cancelEdit" {
			pr.step = "confirm"

			p.setPreparing(userID, pr)

			return p.showConfirmation(ctx, chatID, pr.sleepTime, pr.wakeTime)
		}

		sleepTime, errorMessage := parseUserTime(text)
		if errorMessage != "" {
			return p.tg.SendMessage(ctx, chatID, errorMessage)
		}

		pr.proposedSleepTime = sleepTime
		pr.step = "wake_time"

		p.setPreparing(userID, pr)

		keyboard := editInputKeyboard()

		return p.tg.SendMessageWithButton(ctx, chatID, msgWokeUp, keyboard)
	}

	if text == "addtime:cancel" {
		p.mu.Lock()
		delete(p.preparingRecord, userID)
		p.mu.Unlock()

		return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
	}

	sleepTime, errorMessage := parseUserTime(text)
	if errorMessage != "" {
		return p.tg.SendMessage(ctx, chatID, errorMessage)
	}

	pr.sleepTime = sleepTime
	pr.step = "wake_time"

	p.setPreparing(userID, pr)

	keyboard := telegram.InlineKeyboardMarkup{
		Keyboard: [][]telegram.InlineKeyboardButton{
			{
				{Text: "Отменить запись", CallbackData: "addtime:cancel"},
			},
		},
	}

	return p.tg.SendMessageWithButton(ctx, chatID, msgWokeUp, keyboard)
}

func (p *Processor) handleWakeTime(ctx context.Context, chatID, userID int64, text string, pr PreparingRecord) error {
	if pr.mode == "edit" {
		if text == "addtime:cancelEdit" {
			pr.step = "confirm"

			p.setPreparing(userID, pr)

			return p.showConfirmation(ctx, chatID, pr.sleepTime, pr.wakeTime)
		}

		if text == "addtime:cancel" {
			p.mu.Lock()
			delete(p.preparingRecord, userID)
			p.mu.Unlock()

			return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
		}

		wakeTime, parseErr := parsSleepTime(text, userLocation)
		if parseErr != nil {
			return p.tg.SendMessage(ctx, chatID, msgWrongTime)
		}

		if !wakeTime.After(pr.sleepTime) {
			return p.tg.SendMessage(ctx, chatID, msgFellWokeUpErr)
		}

		if wakeTime.After(time.Now().In(userLocation)) {
			return p.tg.SendMessage(ctx, chatID, msgFutureTime)
		}

		pr.wakeTime = wakeTime
		pr.step = "confirm"

		p.setPreparing(userID, pr)

		return p.showConfirmation(ctx, chatID, pr.sleepTime, pr.wakeTime)
	}

	if pr.mode == "editBoth" {
		if text == "addtime:cancelEdit" {
			pr.step = "confirm"

			p.setPreparing(userID, pr)

			return p.showConfirmation(ctx, chatID, pr.sleepTime, pr.wakeTime)
		}

		wakeTime, parseErr := parsSleepTime(text, userLocation)
		if parseErr != nil {
			return p.tg.SendMessage(ctx, chatID, msgWrongTime)
		}

		if !wakeTime.After(pr.proposedSleepTime) {
			return p.tg.SendMessage(ctx, chatID, msgFellWokeUpErr)
		}

		if wakeTime.After(time.Now().In(userLocation)) {
			return p.tg.SendMessage(ctx, chatID, msgFutureTime)
		}

		duration := wakeTime.Sub(pr.proposedSleepTime)
		if duration > 14*time.Hour {
			return p.tg.SendMessage(ctx, chatID, msgBadDuration)
		}

		pr.proposedWakeTime = wakeTime
		pr.step = "confirm"

		p.setPreparing(userID, pr)

		summary := fmt.Sprintf(
			"Проверь запись: %s - %s. Продолжительность сна : %d ч %d мин. Всё верно? да/нет",
			formateSleepDate(pr.proposedSleepTime),
			formateSleepDate(pr.proposedWakeTime),
			int(duration.Hours()),
			int(duration.Minutes())%60,
		)

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Да", CallbackData: "addtime:ok"},
					{Text: "Нет, изменить", CallbackData: "addtime:edit"},
					{Text: "Отменить изменения", CallbackData: "addtime:cancelEdit"},
				},
			},
		}

		return p.tg.SendMessageWithButton(ctx, chatID, summary, keyboard)
	}

	if text == "addtime:cancel" {
		p.mu.Lock()
		delete(p.preparingRecord, userID)
		p.mu.Unlock()

		return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
	}

	wakeTime, errorMessage := parseUserTime(text)
	if errorMessage != "" {
		return p.tg.SendMessage(ctx, chatID, errorMessage)
	}

	sleepTime := pr.sleepTime
	if pr.mode == "editBoth" {
		sleepTime = pr.proposedSleepTime
	}

	errorMessage = validateSleepInterval(sleepTime, wakeTime)
	if errorMessage != "" {
		return p.tg.SendMessage(ctx, chatID, errorMessage)
	}

	pr.wakeTime = wakeTime
	pr.step = "confirm"

	p.setPreparing(userID, pr)

	return p.showConfirmation(ctx, chatID, pr.sleepTime, pr.wakeTime)
}

func (p *Processor) handleConfirm(ctx context.Context, chatID, userID int64, text string, pr PreparingRecord) error {
	if pr.mode == "editBoth" && text == "addtime:cancelEdit" {
		pr.proposedSleepTime = time.Time{}
		pr.proposedWakeTime = time.Time{}
		pr.step = "confirm"
		pr.mode = "create"

		p.setPreparing(userID, pr)

		return p.showConfirmation(ctx, chatID, pr.sleepTime, pr.wakeTime)
	}

	if text == "addtime:edit" {
		pr.step = "choose_edit"
		pr.mode = "edit"

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Изменить время когда уснул", CallbackData: "addtime:editFell"},
					{Text: "Изменить время когда проснулся", CallbackData: "addtime:editWoke"},
					{Text: "Изменить оба времени", CallbackData: "addtime:all"},
				},
			},
		}

		p.setPreparing(userID, pr)

		return p.tg.SendMessageWithButton(ctx, chatID, msgWhatEdit, keyboard)
	}

	if text == "addtime:no" {
		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Исправить запись", CallbackData: "addtime:edit"},
					{Text: "Отменить запись", CallbackData: "addtime:cancel"},
				},
			},
		}

		pr.step = "edit"

		p.setPreparing(userID, pr)

		return p.tg.SendMessageWithButton(ctx, chatID, msgEditOrDelete, keyboard)
	}

	sleepTime := pr.sleepTime
	wakeTime := pr.wakeTime

	if pr.mode == "editBoth" {
		sleepTime = pr.proposedSleepTime
		wakeTime = pr.proposedWakeTime
	}

	if text != "addtime:ok" {
		return p.tg.SendMessage(ctx, chatID, "Выбери действие кнопкой выше")
	}

	record := storage.SleepRecord{
		UserID:       userID,
		FellAsleepAT: sleepTime,
		WokeUpAt:     wakeTime,
	}

	if err := p.recordService.SaveRecord(ctx, &record); err != nil {
		return err
	}

	p.mu.Lock()
	delete(p.preparingRecord, userID)
	p.mu.Unlock()

	duration := wakeTime.Sub(sleepTime)
	return p.tg.SendMessage(ctx, chatID, fmt.Sprintf(
		"Сохранил ✅\n\nПродолжительность сна: %d ч %d мин.",
		int(duration.Hours()),
		int(duration.Minutes())%60,
	))
}

func (p *Processor) handleEdit(ctx context.Context, chatID, userID int64, text string, pr PreparingRecord) error {
	if text == "addtime:cancel" {
		p.mu.Lock()
		delete(p.preparingRecord, userID)
		p.mu.Unlock()

		return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
	}

	keyboard := telegram.InlineKeyboardMarkup{
		Keyboard: [][]telegram.InlineKeyboardButton{
			{
				{Text: "Изменить время когда уснул", CallbackData: "addtime:editFell"},
				{Text: "Изменить время когда проснулся", CallbackData: "addtime:editWoke"},
				{Text: "Изменить оба времени", CallbackData: "addtime:all"},
			},
		},
	}

	pr.step = "choose_edit"
	pr.mode = "edit"

	p.setPreparing(userID, pr)

	return p.tg.SendMessageWithButton(ctx, chatID, msgWhatEdit, keyboard)
}

func (p *Processor) handleChoseEdit(ctx context.Context, chatID, userID int64, text string, pr PreparingRecord) error {
	switch text {
	case "addtime:editFell":
		pr.mode = "edit"
		pr.step = "sleep_time"

		keyboard := editInputKeyboard()

		p.setPreparing(userID, pr)

		return p.tg.SendMessageWithButton(ctx, chatID, msgFellSleep, keyboard)
	case "addtime:editWoke":
		pr.mode = "edit"
		pr.step = "wake_time"

		keyboard := editInputKeyboard()

		p.setPreparing(userID, pr)

		return p.tg.SendMessageWithButton(ctx, chatID, msgWokeUp, keyboard)
	case "addtime:all":
		pr.mode = "editBoth"
		pr.step = "sleep_time"
		pr.proposedSleepTime = time.Time{}
		pr.proposedWakeTime = time.Time{}

		keyboard := editInputKeyboard()

		p.setPreparing(userID, pr)

		return p.tg.SendMessageWithButton(ctx, chatID, msgFellSleep, keyboard)
	default:
		return p.tg.SendMessage(ctx, chatID, msgWrongTime)
	}
}

func (p *Processor) addMany(ctx context.Context, chatID, userID int64, text string) (err error) {
	defer func() { err = e.WrapIfErr("can't do command: save many", err) }()

	if strings.TrimSpace(text) == "/addmany" {
		p.mu.Lock()
		p.preparingRecord[userID] = PreparingRecord{
			userID:  userID,
			step:    "add_times",
			mode:    "create",
			records: make([]manyTime, 0),
		}
		p.mu.Unlock()

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Отменить запись", CallbackData: "addMany:cancel"},
				},
			},
		}

		return p.tg.SendMessageWithButton(ctx, chatID, msgAddMany, keyboard)
	}

	p.mu.Lock()
	pr, ok := p.preparingRecord[userID]
	p.mu.Unlock()

	if !ok {
		return p.tg.SendMessage(ctx, chatID, msgAddErr)
	}

	switch pr.step {
	case "add_times":
		if text == "addMany:cancel" {
			p.mu.Lock()
			delete(p.preparingRecord, userID)
			p.mu.Unlock()

			return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
		}

		if pr.mode == "create" {

			records, msgError := parseSleepRecords(text)
			if msgError != nil {
				return p.tg.SendMessage(ctx, chatID, msgError.Error())
			}

			pr.step = "confirm_many"
			pr.records = records

			p.setPreparing(userID, pr)

		}

		return p.showConfirmationMany(ctx, chatID, pr.records)
	case "confirm_many":
		if text == "addMany:no" {
			p.mu.Lock()
			delete(p.preparingRecord, userID)
			p.mu.Unlock()

			return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
		}

		if text != "addMany:ok" {
			return p.tg.SendMessage(ctx, chatID, "Выбери действие кнопкой выше")
		}

		var summary strings.Builder
		summary.WriteString("Сохранил эти периоды сна:\n")

		records := make([]storage.SleepRecord, 0, len(pr.records))

		for i, record := range pr.records {
			records = append(records, storage.SleepRecord{
				UserID:       userID,
				FellAsleepAT: record.sleepTime,
				WokeUpAt:     record.wakeTime,
			})

			period := fmt.Sprintf("%d. %s - %s\n", i+1, record.sleepTime.Format(layout), record.wakeTime.Format(layout))
			summary.WriteString(period)
		}

		if err := p.recordService.SaveRecords(ctx, records); err != nil {
			return err
		}

		p.mu.Lock()
		delete(p.preparingRecord, userID)
		p.mu.Unlock()

		return p.tg.SendMessage(ctx, chatID, summary.String())

	default:
		return p.tg.SendMessage(ctx, chatID, msgWrongTimes)
	}
}

func (p *Processor) addSimply(ctx context.Context, chatID, userID int64, text string) (err error) {
	defer func() { err = e.WrapIfErr("can't do command: save simply", err) }()

	if strings.TrimSpace(text) == "/addsimply" {
		p.mu.Lock()
		p.preparingRecord[userID] = PreparingRecord{
			userID: userID,
			step:   "sleep_time_simply",
			mode:   "create",
		}
		p.mu.Unlock()

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Сегодня", CallbackData: "addSimply:0"},
					{Text: "Вчера", CallbackData: "addSimply:1"},
					{Text: "Позавчера", CallbackData: "addSimply:2"},
					{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
				},
			},
		}

		return p.tg.SendMessageWithButton(ctx, chatID, msgSleepDay, keyboard)
	}

	p.mu.Lock()
	pr, ok := p.preparingRecord[userID]
	p.mu.Unlock()

	if !ok {
		return p.tg.SendMessage(ctx, chatID, msgAddErr)
	}

	switch pr.step {
	case "sleep_time_simply":
		if pr.mode == "create" {
			switch text {
			case "addSimply:0":
				label := time.Now().Format("02.01.2006")

				pr.daySleep = label
				pr.step = "sleep_time_all_simply"

				p.setPreparing(userID, pr)

				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}

				return p.tg.SendMessageWithButton(ctx, chatID, msgSleepHour, keyboard)
			case "addSimply:1":
				label := time.Now().Format("02.01.2006")

				dateTime, err := time.Parse("02.01.2006", label)
				if err != nil {
					return p.tg.SendMessage(ctx, chatID, msgWrongTime)
				}

				duration := 1 * 24 * time.Hour
				newDate := dateTime.Add(-duration)

				pr.daySleep = newDate.Format("02.01.2006")
				pr.step = "sleep_time_all_simply"

				p.setPreparing(userID, pr)

				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}

				return p.tg.SendMessageWithButton(ctx, chatID, msgSleepHour, keyboard)

			case "addSimply:2":
				label := time.Now().Format("02.01.2006")

				dateTime, err := time.Parse("02.01.2006", label)
				if err != nil {
					return p.tg.SendMessage(ctx, chatID, msgWrongTime)
				}

				duration := 2 * 24 * time.Hour
				newDate := dateTime.Add(-duration)

				pr.daySleep = newDate.Format("02.01.2006")
				pr.step = "sleep_time_all_simply"

				p.setPreparing(userID, pr)

				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}

				return p.tg.SendMessageWithButton(ctx, chatID, msgSleepHour, keyboard)
			case "addSimply:cancel":
				p.mu.Lock()
				delete(p.preparingRecord, userID)
				p.mu.Unlock()

				return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
			default:
				return p.tg.SendMessage(ctx, chatID, "Выбери кнопку выше")
			}
		}
		return p.tg.SendMessage(ctx, chatID, msgUnknownCommand)
	case "sleep_time_all_simply":
		if pr.mode == "create" {
			if text == "addSimply:cancel" {
				p.mu.Lock()
				delete(p.preparingRecord, userID)
				p.mu.Unlock()

				return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
			}

			hoursStr, minutesStr, ok := strings.Cut(text, ":")
			if !ok {
				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}
				return p.tg.SendMessageWithButton(ctx, chatID, "Пришли время в формате ЧЧ:ММ", keyboard)
			}

			hoursInt, err := strconv.Atoi(hoursStr)
			if err != nil {
				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}
				return p.tg.SendMessageWithButton(ctx, chatID, "Пришли время в формате ЧЧ:ММ", keyboard)
			}

			minutesInt, err := strconv.Atoi(minutesStr)
			if err != nil {
				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}
				return p.tg.SendMessageWithButton(ctx, chatID, "Пришли время в формате ЧЧ:ММ", keyboard)
			}

			if minutesInt > 59 || hoursInt > 23 {
				return p.tg.SendMessage(ctx, chatID, "На нашей планете максимальное время 23:59, чёт не так ввёл")
			}

			allSleepTime := pr.daySleep + " " + text

			sleepTime, errorMessage := parseUserTime(allSleepTime)
			if errorMessage != "" {
				return p.tg.SendMessage(ctx, chatID, errorMessage)
			}

			pr.sleepTime = sleepTime
			pr.step = "wake_time_simply"

			p.setPreparing(userID, pr)

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Сегодня", CallbackData: "addSimply:0"},
						{Text: "Вчера", CallbackData: "addSimply:1"},
						{Text: "Позавчера", CallbackData: "addSimply:2"},
						{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
					},
				},
			}

			return p.tg.SendMessageWithButton(ctx, chatID, msgWakeDay, keyboard)
		}
		return p.tg.SendMessage(ctx, chatID, msgUnknownCommand)

	case "wake_time_simply":
		if pr.mode == "create" {
			switch text {
			case "addSimply:0":
				timeWake := time.Now()

				if timeWake.Sub(pr.sleepTime) > 24*time.Hour {
					return p.tg.SendMessage(ctx, chatID, "Не верю что ты спал больше суток, проверь выбор дня")
				}

				if !timeWake.After(pr.sleepTime) {
					return p.tg.SendMessage(ctx, chatID, msgWrongTime)
				}

				dayWake := timeWake.Format("02.01.2006")

				pr.dayWake = dayWake
				pr.step = "wake_time_all_simply"

				p.setPreparing(userID, pr)

				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}

				return p.tg.SendMessageWithButton(ctx, chatID, msgWakeHour, keyboard)
			case "addSimply:1":
				duration := 1 * 24 * time.Hour

				timeWake := time.Now().Add(-duration)

				if timeWake.Sub(pr.sleepTime) > 24*time.Hour {
					return p.tg.SendMessage(ctx, chatID, "Не верю что ты спал больше суток, проверь выбор дня")
				}

				if !timeWake.After(pr.sleepTime) {
					return p.tg.SendMessage(ctx, chatID, "Ты не мог проснуться позже чем уснул, попробуй заново")
				}

				dayWake := timeWake.Format("02.01.2006")

				pr.dayWake = dayWake
				pr.step = "wake_time_all_simply"

				p.setPreparing(userID, pr)

				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}

				return p.tg.SendMessageWithButton(ctx, chatID, msgWakeHour, keyboard)
			case "addSimply:2":
				duration := 2 * 24 * time.Hour

				timeWake := time.Now().Add(-duration)

				if timeWake.Sub(pr.sleepTime) > 24*time.Hour {
					return p.tg.SendMessage(ctx, chatID, "Не верю что ты спал больше суток, проверь выбор дня")
				}

				if !timeWake.After(pr.sleepTime) {
					return p.tg.SendMessage(ctx, chatID, msgWrongTime)
				}

				dayWake := timeWake.Format("02.01.2006")

				pr.dayWake = dayWake
				pr.step = "wake_time_all_simply"

				p.setPreparing(userID, pr)

				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}

				return p.tg.SendMessageWithButton(ctx, chatID, msgWakeHour, keyboard)
			case "addSimply:cancel":
				p.mu.Lock()
				delete(p.preparingRecord, userID)
				p.mu.Unlock()

				return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
			default:
				return p.tg.SendMessage(ctx, chatID, "Выбери кнопку выше")
			}
		}
		return p.tg.SendMessage(ctx, chatID, msgUnknownCommand)

	case "wake_time_all_simply":
		if pr.mode == "create" {
			if text == "addSimply:cancel" {
				p.mu.Lock()
				delete(p.preparingRecord, userID)
				p.mu.Unlock()

				return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
			}

			hoursStr, minutesStr, ok := strings.Cut(text, ":")
			if !ok {
				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}
				return p.tg.SendMessageWithButton(ctx, chatID, "Пришли время в формате ЧЧ:ММ", keyboard)
			}

			hoursInt, err := strconv.Atoi(hoursStr)
			if err != nil {
				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}
				return p.tg.SendMessageWithButton(ctx, chatID, "Пришли время в формате ЧЧ:ММ", keyboard)
			}

			minutesInt, err := strconv.Atoi(minutesStr)
			if err != nil {
				keyboard := telegram.InlineKeyboardMarkup{
					Keyboard: [][]telegram.InlineKeyboardButton{
						{
							{Text: "Отменить запись", CallbackData: "addSimply:cancel"},
						},
					},
				}
				return p.tg.SendMessageWithButton(ctx, chatID, "Пришли время в формате ЧЧ:ММ", keyboard)
			}

			if minutesInt > 59 || hoursInt > 23 {
				return p.tg.SendMessage(ctx, chatID, "На нашей планете максимальное время 23:59, чёт не так ввёл")
			}

			allWakeTime := pr.dayWake + " " + text

			wakeTime, errorMessage := parseUserTime(allWakeTime)
			if errorMessage != "" {
				return p.tg.SendMessage(ctx, chatID, errorMessage)
			}

			errorMessage = validateSleepInterval(pr.sleepTime, wakeTime)
			if errorMessage != "" {
				return p.tg.SendMessage(ctx, chatID, errorMessage)
			}

			pr.wakeTime = wakeTime
			pr.step = "confirm_simply"

			p.setPreparing(userID, pr)

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Да", CallbackData: "addSimply:ok"},
						{Text: "Нет", CallbackData: "addSimply:no"},
					},
				},
			}

			duration := pr.wakeTime.Sub(pr.sleepTime)

			summary := fmt.Sprintf(
				"Сохранить запись: %s - %s?\nПродолжительность сна : %d ч %d мин.",
				formateSleepDate(pr.sleepTime),
				formateSleepDate(pr.wakeTime),
				int(duration.Hours()),
				int(duration.Minutes())%60,
			)
			return p.tg.SendMessageWithButton(ctx, chatID, summary, keyboard)
		}
		return p.tg.SendMessage(ctx, chatID, msgUnknownCommand)

	case "confirm_simply":
		if pr.mode == "create" {
			switch text {
			case "addSimply:no":
				p.mu.Lock()
				delete(p.preparingRecord, userID)
				p.mu.Unlock()

				return p.tg.SendMessage(ctx, chatID, msgCancelRecord)
			case "addSimply:ok":
				sleepTime := pr.sleepTime
				wakeTime := pr.wakeTime

				record := storage.SleepRecord{
					UserID:       userID,
					FellAsleepAT: sleepTime,
					WokeUpAt:     wakeTime,
				}

				if err := p.recordService.SaveRecord(ctx, &record); err != nil {
					return err
				}

				p.mu.Lock()
				delete(p.preparingRecord, userID)
				p.mu.Unlock()

				duration := wakeTime.Sub(sleepTime)
				return p.tg.SendMessage(ctx, chatID, fmt.Sprintf(
					"Сохранил ✅\n\nПродолжительность сна: %d ч %d мин.",
					int(duration.Hours()),
					int(duration.Minutes())%60,
				))

			default:
				return p.tg.SendMessage(ctx, chatID, "Выбери действие кнопкой выше")
			}
		}
		return p.tg.SendMessage(ctx, chatID, msgUnknownCommand)
	default:
		return p.tg.SendMessage(ctx, chatID, msgWrongTime)
	}
}

func (p *Processor) stat(ctx context.Context, userID, chatID int64, text string) (err error) {
	defer func() { err = e.WrapIfErr("can't do command: view stat", err) }()

	text = strings.TrimSpace(text)

	if strings.TrimSpace(text) == "/stat" {
		p.mu.Lock()
		p.preparingStat[userID] = PreparingStat{
			userID: userID,
			step:   "chose_period",
		}
		p.mu.Unlock()

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "7 дней", CallbackData: "stat:7"},
					{Text: "14 дней", CallbackData: "stat:14"},
					{Text: "Месяц", CallbackData: "stat:month"},
				},
			},
		}

		return p.tg.SendMessageWithButton(ctx, chatID, msgStat, keyboard)
	}

	p.mu.Lock()
	pr, ok := p.preparingStat[userID]
	p.mu.Unlock()

	if !ok {
		return p.tg.SendMessage(ctx, chatID, "Для начала выбери команду /stat или введи её в чат")
	}

	switch pr.step {
	case "chose_period":
		from, to, ok := statPeriod(text, time.Now().In(userLocation))
		if !ok {
			return p.tg.SendMessage(ctx, chatID, msgStatErr)
		}

		records, err := p.recordService.GetRecords(ctx, userID, from, to)
		if err != nil {
			return err
		}

		p.mu.Lock()
		delete(p.preparingStat, userID)
		p.mu.Unlock()

		if len(records) == 0 {
			return p.tg.SendMessage(ctx, chatID, msgNoRecords)
		}

		message := formatStat(records, from, to)
		return p.tg.SendMessage(ctx, chatID, message)
	default:
		p.mu.Lock()
		delete(p.preparingStat, userID)
		p.mu.Unlock()

		return p.tg.SendMessage(ctx, chatID, msgStatErr)
	}
}

func (p *Processor) sendInfo(ctx context.Context, chatID int64) error {
	return p.tg.SendMessage(ctx, chatID, msgInfo)
}

func (p *Processor) sendHello(ctx context.Context, chatID int64) error {
	return p.tg.SendMessage(ctx, chatID, msgHello)
}

func (p *Processor) sendHelp(ctx context.Context, chatID int64) error {
	return p.tg.SendMessage(ctx, chatID, msgHelp)
}

func (p *Processor) sendRecordInfo(ctx context.Context, chatID int64) error {
	return p.tg.SendMessage(ctx, chatID, msgRecordInfo)
}

func (p *Processor) sendReminderInfo(ctx context.Context, chatID int64) error {
	return p.tg.SendMessage(ctx, chatID, msgReminderInfo)
}

func (p *Processor) checkRecords(ctx context.Context, chatID int64, userID int64, text string) (err error) {
	defer func() { err = e.WrapIfErr("can't do command: check records ", err) }()

	text = strings.TrimSpace(text)

	if strings.TrimSpace(text) == "/checkrecords" {
		p.mu.Lock()
		p.PreparingCheck[userID] = PreparingCheck{
			userID: userID,
			step:   "choose_quantity",
		}
		p.mu.Unlock()

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "10 последних", CallbackData: "check:10"},
					{Text: "20 последних", CallbackData: "check:20"},
					{Text: "Все", CallbackData: "check:all"},
				},
			},
		}

		return p.tg.SendMessageWithButton(ctx, chatID, msgCheckQty, keyboard)
	}

	p.mu.Lock()
	pr, ok := p.PreparingCheck[userID]
	p.mu.Unlock()

	if !ok {
		return p.tg.SendMessage(ctx, chatID, "Для проверки записей выбери команду /checkrecords или введи её в чат")
	}

	switch pr.step {
	case "choose_quantity":
		switch text {
		case "check:10":
			limit := 10

			records, err := p.recordService.GetLastRecords(ctx, userID, limit)
			if err != nil {
				return p.tg.SendMessage(ctx, chatID, "Что-то пошло не так")
			}

			if len(records) == 0 {
				p.mu.Lock()
				delete(p.PreparingCheck, userID)
				p.mu.Unlock()

				return p.tg.SendMessage(ctx, chatID, msgEmptyRecordsError)
			}

			var summary strings.Builder
			fmt.Fprintf(&summary, "Нашёл %d записей\n", len(records))

			for i, record := range records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\n\nВыбери кнопку как хочешь изменить 🤔")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить записи", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.limit = 10
			pr.all = false
			pr.step = "choose_edit"
			pr.records = records

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)

		case "check:20":
			limit := 20

			records, err := p.recordService.GetLastRecords(ctx, userID, limit)
			if err != nil {
				return p.tg.SendMessage(ctx, chatID, "Что-то пошло не так")
			}

			if len(records) == 0 {
				p.mu.Lock()
				delete(p.PreparingCheck, userID)
				p.mu.Unlock()

				return p.tg.SendMessage(ctx, chatID, msgEmptyRecordsError)
			}

			var summary strings.Builder
			fmt.Fprintf(&summary, "Нашёл %d записей\n", len(records))

			for i, record := range records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\n\nВыбери кнопку как хочешь изменить 🤔")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить записи", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.limit = 20
			pr.all = false
			pr.step = "choose_edit"
			pr.records = records

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
		case "check:all":
			records, err := p.recordService.GetAllRecords(ctx, userID)
			if err != nil {
				return p.tg.SendMessage(ctx, chatID, "Что-то пошло не так")
			}

			if len(records) == 0 {
				p.mu.Lock()
				delete(p.PreparingCheck, userID)
				p.mu.Unlock()

				return p.tg.SendMessage(ctx, chatID, msgEmptyRecordsError)
			}

			var summary strings.Builder
			fmt.Fprintf(&summary, "Нашёл %d записей\n", len(records))

			for i, record := range records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\n\nВыбери кнопку как хочешь изменить 🤔")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить запись", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.all = true
			pr.limit = 0
			pr.step = "choose_edit"
			pr.records = records

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
		default:
			return p.tg.SendMessage(ctx, chatID, msgChooseButton)
		}

	case "choose_edit":
		switch text {
		case "check:Delete":
			pr.step = "delete_record"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Отменить удаление", CallbackData: "check:DeleteCancel"},
					},
				},
			}

			return p.tg.SendMessageWithButton(ctx, chatID, msgChooseDelete, keyboard)
		case "check:Edit":
			pr.step = "edit_record"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Отменить изменение", CallbackData: "check:EditCancel"},
					},
				},
			}

			return p.tg.SendMessageWithButton(ctx, chatID, msgChooseEdit, keyboard)
		case "check:end":
			p.mu.Lock()
			delete(p.PreparingCheck, userID)
			p.mu.Unlock()

			return p.tg.SendMessage(ctx, chatID, msgCheckFinish)
		default:
			return p.tg.SendMessage(ctx, chatID, msgChooseButton)
		}

	case "delete_record":
		if text == "check:DeleteCancel" {
			var summary strings.Builder
			fmt.Fprintf(&summary, "Отменил удаление записи 😛\n")

			for i, record := range pr.records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\n\nВыбери кнопку как хочешь изменить 🤔")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить запись", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.step = "choose_edit"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
		}

		number, err := strconv.Atoi(text)
		if err != nil {
			return p.tg.SendMessage(ctx, chatID, "Напиши номер записи из списка")
		}

		index := number - 1
		if index < 0 || index >= len(pr.records) {
			return p.tg.SendMessage(ctx, chatID, "Такого номера нет в списке")
		}

		record := pr.records[index]

		err = p.recordService.RemoveRecord(ctx, userID, record.ID)
		if err != nil {
			p.mu.Lock()
			delete(p.PreparingCheck, userID)
			p.mu.Unlock()

			return p.tg.SendMessage(ctx, chatID, msgRemoveError)
		}

		var summary strings.Builder
		fmt.Fprintf(&summary, "Удалил запись: %s - %s\n", formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))

		if err := p.reloadCheckRecords(ctx, userID, &pr); err != nil {
			p.mu.Lock()
			delete(p.PreparingCheck, userID)
			p.mu.Unlock()

			return p.tg.SendMessage(ctx, chatID, msgReloadErrorDelete)
		}

		if len(pr.records) == 0 {
			p.mu.Lock()
			delete(p.PreparingCheck, userID)
			p.mu.Unlock()

			summary.WriteString("\nБольше записей не нашёл, если в будущем захочешь изменить другие записи восопльзуйся командой /checkrecords")

			return p.tg.SendMessage(ctx, chatID, summary.String())
		}

		for i, record := range pr.records {
			fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
		}

		summary.WriteString("\nЧто-то ещё поправим или всё файн?")

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Удалить запись", CallbackData: "check:Delete"},
					{Text: "Изменить запись", CallbackData: "check:Edit"},
					{Text: "Все файн", CallbackData: "check:end"},
				},
			},
		}

		pr.step = "choose_edit"

		p.mu.Lock()
		p.PreparingCheck[userID] = pr
		p.mu.Unlock()

		return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)

	case "edit_record":
		if text == "check:EditCancel" {
			var summary strings.Builder
			fmt.Fprintf(&summary, "Отменил изменение записи 😛\n")

			for i, record := range pr.records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\n\nВыбери кнопку как хочешь изменить 🤔")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить запись", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.step = "choose_edit"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
		}

		number, err := strconv.Atoi(text)
		if err != nil {
			return p.tg.SendMessage(ctx, chatID, "Напиши номер записи из списка")
		}

		index := number - 1
		if index < 0 || index >= len(pr.records) {
			return p.tg.SendMessage(ctx, chatID, "Такого номера нет в списке")
		}

		pr.editRecord = pr.records[index]
		pr.editRecord.UserID = userID
		pr.pendingRecord = pr.editRecord
		pr.step = "choose_edit_field"

		p.mu.Lock()
		p.PreparingCheck[userID] = pr
		p.mu.Unlock()

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Изменить время засыпания", CallbackData: "check:edit_fell_asleep"},
					{Text: "Изменить время пробуждения", CallbackData: "check:edit_woke_up"},
					{Text: "Отменить", CallbackData: "check:cancel"},
				},
			},
		}

		summary := fmt.Sprintf("%s - %s\nВыбери какую часть записи будем менять", formateSleepDate(pr.editRecord.FellAsleepAT), formateSleepDate(pr.editRecord.WokeUpAt))

		return p.tg.SendMessageWithButton(ctx, chatID, summary, keyboard)

	case "choose_edit_field":
		switch text {
		case "check:edit_fell_asleep":
			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Отменить изменение", CallbackData: "check:cancelEdit"},
					},
				},
			}

			pr.step = "edit_fell_asleep"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, msgEditFellSleep, keyboard)
		case "check:edit_woke_up":
			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Отменить изменение", CallbackData: "check:cancelEdit"},
					},
				},
			}

			pr.step = "edit_woke_up"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, msgEditWokeUp, keyboard)
		case "check:cancel":
			var summary strings.Builder
			fmt.Fprintf(&summary, "Отменил изменение записи 😛\n")

			for i, record := range pr.records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\n\nВыбери кнопку как хочешь изменить 🤔")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить запись", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.step = "choose_edit"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
		default:
			return p.tg.SendMessage(ctx, chatID, msgChooseButton)
		}

	case "edit_fell_asleep":
		if text == "check:cancelEdit" {
			var summary strings.Builder
			fmt.Fprintf(&summary, "Отменил изменение записи 😛\n")

			for i, record := range pr.records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\n\nВыбери кнопку как хочешь изменить 🤔")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить запись", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.pendingRecord = pr.editRecord
			pr.step = "choose_edit"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
		}

		newTime, message := parseUserTime(text)
		if message != "" {
			return p.tg.SendMessage(ctx, chatID, message)
		}

		pr.pendingRecord.FellAsleepAT = newTime

		if message := validateSleepInterval(pr.pendingRecord.FellAsleepAT, pr.pendingRecord.WokeUpAt); message != "" {
			return p.tg.SendMessage(ctx, chatID, message)
		}

		pr.step = "confirm_edit"

		p.mu.Lock()
		p.PreparingCheck[userID] = pr
		p.mu.Unlock()

		summary := fmt.Sprintf("Новый интервал: %s - %s\n\nСохранить?", formateSleepDate(pr.pendingRecord.FellAsleepAT), formateSleepDate(pr.pendingRecord.WokeUpAt))

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Да", CallbackData: "check:ok"},
					{Text: "Нет", CallbackData: "check:no"},
				},
			},
		}

		return p.tg.SendMessageWithButton(ctx, chatID, summary, keyboard)

	case "edit_woke_up":
		if text == "check:cancelEdit" {
			var summary strings.Builder
			fmt.Fprintf(&summary, "Отменил изменение записи 😛\n")

			for i, record := range pr.records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\n\nВыбери кнопку как хочешь изменить 🤔")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить запись", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.pendingRecord = pr.editRecord
			pr.step = "choose_edit"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
		}

		newTime, message := parseUserTime(text)
		if message != "" {
			return p.tg.SendMessage(ctx, chatID, message)
		}

		pr.pendingRecord.WokeUpAt = newTime

		if message := validateSleepInterval(pr.pendingRecord.FellAsleepAT, pr.pendingRecord.WokeUpAt); message != "" {
			return p.tg.SendMessage(ctx, chatID, message)
		}

		pr.step = "confirm_edit"

		p.mu.Lock()
		p.PreparingCheck[userID] = pr
		p.mu.Unlock()

		summary := fmt.Sprintf("Новый интервал: %s - %s\n\nСохранить?", formateSleepDate(pr.pendingRecord.FellAsleepAT), formateSleepDate(pr.pendingRecord.WokeUpAt))

		keyboard := telegram.InlineKeyboardMarkup{
			Keyboard: [][]telegram.InlineKeyboardButton{
				{
					{Text: "Да", CallbackData: "check:ok"},
					{Text: "Нет", CallbackData: "check:no"},
				},
			},
		}

		return p.tg.SendMessageWithButton(ctx, chatID, summary, keyboard)

	case "confirm_edit":
		switch text {
		case "check:ok":
			err := p.recordService.EditRecord(ctx, &pr.pendingRecord)
			if err != nil {
				p.mu.Lock()
				delete(p.PreparingCheck, userID)
				p.mu.Unlock()
				return p.tg.SendMessage(ctx, chatID, msgEditError)
			}

			var summary strings.Builder
			fmt.Fprintf(&summary, "Изменил запись %s - %s\n", formateSleepDate(pr.pendingRecord.FellAsleepAT), formateSleepDate(pr.pendingRecord.WokeUpAt))

			err = p.reloadCheckRecords(ctx, userID, &pr)
			if err != nil {
				p.mu.Lock()
				delete(p.PreparingCheck, userID)
				p.mu.Unlock()

				return p.tg.SendMessage(ctx, chatID, msgReloadErrorEdit)
			}

			for i, record := range pr.records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\nЧто-то ещё поправим или всё файн?")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить запись", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.step = "choose_edit"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
		case "check:no":
			var summary strings.Builder
			fmt.Fprintf(&summary, "Отменил изменение записи 😛\n")

			for i, record := range pr.records {
				fmt.Fprintf(&summary, "\n%d. %s - %s", i+1, formateSleepDate(record.FellAsleepAT), formateSleepDate(record.WokeUpAt))
			}

			summary.WriteString("\n\nВыбери кнопку как хочешь изменить 🤔")

			keyboard := telegram.InlineKeyboardMarkup{
				Keyboard: [][]telegram.InlineKeyboardButton{
					{
						{Text: "Удалить запись", CallbackData: "check:Delete"},
						{Text: "Изменить запись", CallbackData: "check:Edit"},
						{Text: "Все файн", CallbackData: "check:end"},
					},
				},
			}

			pr.pendingRecord = pr.editRecord
			pr.step = "choose_edit"

			p.mu.Lock()
			p.PreparingCheck[userID] = pr
			p.mu.Unlock()

			return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
		default:
			return p.tg.SendMessage(ctx, chatID, msgChooseButton)
		}

	default:
		return p.tg.SendMessage(ctx, chatID, msgChooseButton)
	}
}

func (p *Processor) showConfirmation(ctx context.Context, chatID int64, sleepTime, wakeTime time.Time) error {
	duration := wakeTime.Sub(sleepTime)
	maxSleepDuration := 14 * time.Hour

	if duration > maxSleepDuration {
		return p.tg.SendMessage(ctx, chatID, msgBadDuration)
	}

	keyboard := telegram.InlineKeyboardMarkup{
		Keyboard: [][]telegram.InlineKeyboardButton{
			{
				{Text: "Да", CallbackData: "addtime:ok"},
				{Text: "Нет", CallbackData: "addtime:no"},
			},
		},
	}

	summary := fmt.Sprintf(
		"Проверь запись: %s - %s.\nПродолжительность сна : %d ч %d мин. Всё верно?",
		formateSleepDate(sleepTime),
		formateSleepDate(wakeTime),
		int(duration.Hours()),
		int(duration.Minutes())%60,
	)
	return p.tg.SendMessageWithButton(ctx, chatID, summary, keyboard)
}

func (p *Processor) showConfirmationMany(ctx context.Context, chatID int64, records []manyTime) error {
	var summary strings.Builder
	summary.WriteString("Проверь запись:\n")

	for i, record := range records {
		duration := record.wakeTime.Sub(record.sleepTime)
		maxSleepDuration := 14 * time.Hour

		if duration > maxSleepDuration {
			return p.tg.SendMessage(ctx, chatID, msgBadDuration)
		}

		periods := fmt.Sprintf(
			"%d. %s - %s. Продолжительность сна: %d ч %d мин.\n",
			i+1,
			record.sleepTime.Format(layout),
			record.wakeTime.Format(layout),
			int(duration.Hours()),
			int(duration.Minutes())%60,
		)

		summary.WriteString(periods)
	}

	summary.WriteString("\nВсё верно?")
	keyboard := telegram.InlineKeyboardMarkup{
		Keyboard: [][]telegram.InlineKeyboardButton{
			{
				{Text: "Да", CallbackData: "addMany:ok"},
				{Text: "Нет", CallbackData: "addMany:no"},
			},
		},
	}
	return p.tg.SendMessageWithButton(ctx, chatID, summary.String(), keyboard)
}

func (p *Processor) reloadCheckRecords(ctx context.Context, userID int64, pr *PreparingCheck) error {
	var (
		records []storage.SleepRecord
		err     error
	)

	if pr.all {
		records, err = p.recordService.GetAllRecords(ctx, userID)
	} else {
		records, err = p.recordService.GetLastRecords(ctx, userID, pr.limit)
	}

	if err != nil {
		return err
	}

	pr.records = records
	return nil
}

func statPeriod(text string, now time.Time) (time.Time, time.Time, bool) {
	var duration time.Duration

	switch strings.TrimSpace(text) {
	case "stat:7":
		duration = 7 * 24 * time.Hour
	case "stat:14":
		duration = 14 * 24 * time.Hour
	case "stat:month":
		duration = 30 * 24 * time.Hour
	default:
		return time.Time{}, time.Time{}, false
	}

	return now.Add(-duration), now, true
}

func formatStat(records []storage.SleepRecord, from, to time.Time) string {
	var b strings.Builder

	fmt.Fprintf(
		&b,
		"Сводка за %s - %s 💤\nНайдено записей: %d\n\n",
		from.Format("02.01.2006"),
		to.Format("02.01.2006"),
		len(records),
	)

	for _, record := range records {
		duration := record.WokeUpAt.Sub(record.FellAsleepAT)
		hours := int(duration / time.Hour)
		minutes := int((duration % time.Hour) / time.Minute)

		fmt.Fprintf(
			&b,
			"%s — %s · %d ч %d мин\n",
			record.FellAsleepAT.In(userLocation).Format("02.01.2006 15:04"),
			record.WokeUpAt.In(userLocation).Format("02.01.2006 15:04"),
			hours,
			minutes,
		)
	}

	return strings.TrimSpace(b.String())
}

func parseUserTime(text string) (time.Time, string) {
	t, err := parsSleepTime(text, userLocation)
	if err != nil {
		return time.Time{}, msgWrongTime
	}

	if t.After(time.Now().In(userLocation)) {
		return time.Time{}, msgFutureTime
	}

	return t, ""
}

func validateSleepInterval(sleepTime, wakeTime time.Time) string {
	if !wakeTime.After(sleepTime) {
		return msgFellWokeUpErr
	}

	duration := wakeTime.Sub(sleepTime)
	if duration > 14*time.Hour {
		return msgBadDuration
	}

	return ""
}

func (p *Processor) setPreparing(userID int64, pr PreparingRecord) {
	p.mu.Lock()
	p.preparingRecord[userID] = pr
	p.mu.Unlock()
}

func editInputKeyboard() telegram.InlineKeyboardMarkup {
	return telegram.InlineKeyboardMarkup{
		Keyboard: [][]telegram.InlineKeyboardButton{
			{
				{Text: "Отменить изменение", CallbackData: "addtime:cancelEdit"},
				{Text: "Отменить запись", CallbackData: "addtime:cancel"},
			},
		},
	}
}

func parseSleepRecords(input string) ([]manyTime, error) {
	records := strings.Split(input, ",")

	res := []manyTime{}

	for i, record := range records {
		record = strings.TrimSpace(record)

		dates := strings.SplitN(record, "-", 2)

		if len(dates) != 2 {
			return nil, fmt.Errorf("Не все даты введены в нужном формате")
		}

		start := strings.TrimSpace(dates[0])
		end := strings.TrimSpace(dates[1])
		if start == "" || end == "" {
			return nil, fmt.Errorf("%d. %s или %s не могут быть пустыми", i+1, start, end)
		}

		startTime, err := time.ParseInLocation(layout, strings.TrimRight(dates[0], " "), time.Local)
		if err != nil {
			return nil, fmt.Errorf("%d. Не удалось прочитать время засыпания. Укажи его в формате ДД.ММ.ГГГГ ЧЧ:ММ", i+1)
		}

		endTime, err := time.ParseInLocation(layout, strings.TrimSpace(dates[1]), time.Local)
		if err != nil {
			return nil, fmt.Errorf("%d. Не удалось прочитать время пробуждения. Укажи его в формате ДД.ММ.ГГГГ ЧЧ:ММ", i+1)
		}

		if !endTime.After(startTime) {
			return nil, fmt.Errorf("%d. %s - %s время пробуждения должно быть после времени отхода ко сну", i+1, startTime.Format(layout), endTime.Format(layout))
		}

		sleepRecord := manyTime{
			sleepTime: startTime,
			wakeTime:  endTime,
		}

		res = append(res, sleepRecord)
	}

	return res, nil
}

func formateSleepDate(t time.Time) string {
	t = t.In(userLocation)

	return fmt.Sprintf(
		"%d %s %d, %02d:%02d",
		t.Day(),
		rusMonth[t.Month()-1],
		t.Year(),
		t.Hour(),
		t.Minute(),
	)
}

func parsSleepTime(text string, loc *time.Location) (time.Time, error) {
	t, err := time.ParseInLocation(layout, strings.TrimSpace(text), loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("Ожидаю дату в формате ДД.ММ.ГГГГ ЧЧ:ММ: %w", err)
	}

	return t, nil
}
