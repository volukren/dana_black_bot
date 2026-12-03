package i18n

var en = Messages{
	Name:   "English",
	plural: pluralOne,

	Reminder:            "⏰ <b>%[2]s</b> starts in %[1]s",
	InOneHour:           "an hour",
	Hours:               Plural{One: "%d hour", Other: "%d hours"},
	Minutes:             Plural{One: "%d minute", Other: "%d minutes"},
	HoursMinutes:        "%[1]s %[2]s",
	MainCardStarted:     "The main card has started",
	PrelimsStarted:      "The prelims have started",
	EarlyPrelimsStarted: "The early prelims have started",
	SegmentStarted:      "“%s” has started",
	MainCard:            "main card",
	Prelims:             "prelims",
	EarlyPrelims:        "early prelims",
	MainEventStarting:   "🥊 The main event is starting!",
	FightResult:         "Fight result",
	MainEventResult:     "Main event",
	EventFinished:       "✅ <b>%s</b> is over",
	MainCardResults:     "Main card results:",
	Defeated:            "<b>%[1]s</b> def. %[2]s",
	NoWinner:            "no winner",
	Round:               "round %d",
	TitleFight:          "Title fight",
	Women:               "Women's %s",
	Methods: map[string]string{
		"U Dec": "unanimous decision",
		"S Dec": "split decision",
		"M Dec": "majority decision",
		"Sub":   "submission",
		"DQ":    "disqualification",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "Strawweight",
		"Flyweight":         "Flyweight",
		"Bantamweight":      "Bantamweight",
		"Featherweight":     "Featherweight",
		"Lightweight":       "Lightweight",
		"Welterweight":      "Welterweight",
		"Middleweight":      "Middleweight",
		"Light Heavyweight": "Light Heavyweight",
		"Heavyweight":       "Heavyweight",
		"Catchweight":       "Catchweight",
	},
	DateLayout:  "Jan 2, 15:04 MST",
	TimeShownIn: "Times are shown in %s. Choose your time zone with /tz",

	Commands: Commands{
		Start: "Subscribe to notifications",
		Next:  "Next event and fight card",
		Tz:    "Time zone",
		Lang:  "Language",
		Stop:  "Unsubscribe",
		Help:  "What the bot can do",
	},
	Help: `I send notifications about UFC events:
• ⏰ an hour before the event starts — with the full fight card;
• 🔔 when the prelims and the main card begin;
• 🥊 when the main event begins;
• 🏁 the result of every fight;
• ✅ the event summary.

/next — next event
/tz — change time zone
/lang — change language
/stop — unsubscribe
/start — subscribe again`,
	SubscribeFailed:   "Couldn't subscribe, please try again later.",
	Subscribed:        "Done, you're subscribed! 🥊",
	AlreadySubscribed: "You're already subscribed. /next — next event.",
	UnsubscribeFailed: "Couldn't unsubscribe, please try again later.",
	Unsubscribed:      "You've unsubscribed. To come back — /start.",
	TzPrompt: `🕒 Choose your time zone — I'll show event start times in it.

Your city isn't listed? Send an IANA name or a UTC offset:
<code>/tz Europe/Paris</code>
<code>/tz -5</code>`,
	TzCurrent:      "Current: <b>%s</b>",
	TzSet:          "Time zone: <b>%s</b>",
	TzSaved:        "🕒 Time zone: <b>%s</b>\nChange it — /tz",
	TzUnknown:      "Unknown time zone. Examples: <code>/tz Europe/Paris</code>, <code>/tz -5</code>, or just /tz to pick from a list.",
	SaveFailed:     "Couldn't save, please try again.",
	Saved:          "Saved",
	ScheduleFailed: "Couldn't get the schedule, please try again later.",
	CardFailed:     "Couldn't get the fight card, please try again later.",
	LiveNow:        " — happening right now!",
	NoEvents:       "No upcoming events in the schedule yet.",
	LangPrompt:     "🌐 Choose a language:",
	LangSet:        "🌐 Language: <b>%s</b>\nChange it — /lang",
	TzPresets: []TzPreset{
		{"London", "Europe/London"},
		{"New York", "America/New_York"},
		{"Chicago", "America/Chicago"},
		{"Denver", "America/Denver"},
		{"Phoenix", "America/Phoenix"},
		{"Los Angeles", "America/Los_Angeles"},
		{"Honolulu", "Pacific/Honolulu"},
		{"Johannesburg", "Africa/Johannesburg"},
		{"Dubai", "Asia/Dubai"},
		{"Singapore", "Asia/Singapore"},
		{"Sydney", "Australia/Sydney"},
		{"Auckland", "Pacific/Auckland"},
	},
}
