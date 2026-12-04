package telegram

const (
	//
	msgChooseTimezone = "Ты живешь по московскому времени? 🫠"
	msgLocalTime      = "Пришли желаемое время уведомлений в 24 часовом формате ⏰"
	msgOnlyMoscow     = "Сори, пока раюотаю только на московском времени, учти это при вводе времени уведомления.🙈\n" + msgLocalTime
	msgCancelReminder = "Отменил создание уведомления начни заново командой /setReminder или выбери другую команду 👀"
	msgInvalidTime    = "Пришли время в 24 часовом формате, это ЧЧ:ММ если что ⏰"

	// messages error
	msgErrorSaveReminder = "Не получилось сохранить уведомление, начни заново вызовом команды 🫠"
	msgErrorReminder     = "Чёт пошло не так 😛"
)
