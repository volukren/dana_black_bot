package i18n

var ru = Messages{
	Name:   "Русский",
	plural: pluralRu,

	Reminder:            "⏰ Через %[1]s начнётся <b>%[2]s</b>",
	InOneHour:           "час",
	Hours:               Plural{One: "%d час", Few: "%d часа", Many: "%d часов", Other: "%d часов"},
	Minutes:             Plural{One: "%d минуту", Few: "%d минуты", Many: "%d минут", Other: "%d минут"},
	HoursMinutes:        "%[1]s %[2]s",
	MainCardStarted:     "Начался основной кард",
	PrelimsStarted:      "Начались прелимы",
	EarlyPrelimsStarted: "Начались ранние прелимы",
	SegmentStarted:      "Начался сегмент «%s»",
	MainCard:            "основной кард",
	Prelims:             "прелимы",
	EarlyPrelims:        "ранние прелимы",
	MainEventStarting:   "🥊 Начинается главный бой вечера!",
	FightResult:         "Результат боя",
	MainEventResult:     "Главный бой",
	EventFinished:       "✅ Турнир <b>%s</b> завершён",
	MainCardResults:     "Итоги основного карда:",
	Defeated:            "<b>%[1]s</b> победил(а) %[2]s",
	NoWinner:            "без победителя",
	Round:               "%d-й раунд",
	TitleFight:          "Титульный бой",
	Women:               "%s (жен.)",
	Methods: map[string]string{
		"U Dec": "единогласное решение",
		"S Dec": "раздельное решение",
		"M Dec": "решение большинства",
		"Sub":   "сабмишн",
		"DQ":    "дисквалификация",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "минимальный вес",
		"Flyweight":         "наилегчайший вес",
		"Bantamweight":      "легчайший вес",
		"Featherweight":     "полулёгкий вес",
		"Lightweight":       "лёгкий вес",
		"Welterweight":      "полусредний вес",
		"Middleweight":      "средний вес",
		"Light Heavyweight": "полутяжёлый вес",
		"Heavyweight":       "тяжёлый вес",
		"Catchweight":       "промежуточный вес",
	},
	DateLayout:  "02.01 15:04 MST",
	TimeShownIn: "Время указано по %s. Выбрать свой часовой пояс — /tz",

	Commands: Commands{
		Start: "Подписаться на уведомления",
		Next:  "Ближайший турнир и кард",
		Tz:    "Часовой пояс",
		Lang:  "Язык",
		Stop:  "Отписаться",
		Help:  "Что умеет бот",
	},
	Help: `Я присылаю уведомления о турнирах UFC:
• ⏰ за час до начала турнира — с полным кардом;
• 🔔 когда начинаются прелимы и основной кард;
• 🥊 когда начинается главный бой вечера;
• 🏁 результат каждого боя;
• ✅ итоги турнира.

/next — ближайший турнир
/tz — сменить часовой пояс
/lang — сменить язык
/stop — отписаться
/start — подписаться снова`,
	SubscribeFailed:   "Не получилось подписаться, попробуйте позже.",
	Subscribed:        "Готово, вы подписаны! 🥊",
	AlreadySubscribed: "Вы уже подписаны. /next — ближайший турнир.",
	UnsubscribeFailed: "Не получилось отписаться, попробуйте позже.",
	Unsubscribed:      "Вы отписались. Вернуться — /start.",
	TzPrompt: `🕒 Выберите часовой пояс — в нём я буду показывать время начала турниров.

Нет вашего города? Отправьте IANA-имя или смещение от UTC:
<code>/tz Europe/Paris</code>
<code>/tz +5</code>`,
	TzCurrent:      "Сейчас: <b>%s</b>",
	TzSet:          "Часовой пояс: <b>%s</b>",
	TzSaved:        "🕒 Часовой пояс: <b>%s</b>\nИзменить — /tz",
	TzUnknown:      "Не знаю такой часовой пояс. Примеры: <code>/tz Europe/Paris</code>, <code>/tz +5</code>, или просто /tz для выбора из списка.",
	SaveFailed:     "Не получилось сохранить, попробуйте ещё раз.",
	Saved:          "Сохранено",
	ScheduleFailed: "Не удалось получить расписание, попробуйте позже.",
	CardFailed:     "Не удалось получить кард турнира, попробуйте позже.",
	LiveNow:        " — идёт прямо сейчас!",
	NoEvents:       "Ближайших турниров в расписании пока нет.",
	LangPrompt:     "🌐 Выберите язык:",
	LangSet:        "🌐 Язык: <b>%s</b>\nИзменить — /lang",
	TzPresets: []TzPreset{
		{"Калининград", "Europe/Kaliningrad"},
		{"Москва", "Europe/Moscow"},
		{"Самара", "Europe/Samara"},
		{"Екатеринбург", "Asia/Yekaterinburg"},
		{"Омск", "Asia/Omsk"},
		{"Новосибирск", "Asia/Novosibirsk"},
		{"Красноярск", "Asia/Krasnoyarsk"},
		{"Иркутск", "Asia/Irkutsk"},
		{"Якутск", "Asia/Yakutsk"},
		{"Владивосток", "Asia/Vladivostok"},
		{"Казахстан", "Asia/Almaty"},
		{"Ташкент", "Asia/Tashkent"},
		{"Бишкек", "Asia/Bishkek"},
		{"Душанбе", "Asia/Dushanbe"},
		{"Баку", "Asia/Baku"},
		{"Тбилиси", "Asia/Tbilisi"},
		{"Ереван", "Asia/Yerevan"},
		{"Минск", "Europe/Minsk"},
		{"Киев", "Europe/Kyiv"},
		{"Берлин", "Europe/Berlin"},
		{"Лондон", "Europe/London"},
		{"Дубай", "Asia/Dubai"},
		{"Нью-Йорк", "America/New_York"},
		{"Лос-Анджелес", "America/Los_Angeles"},
	},
}
