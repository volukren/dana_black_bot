package i18n

var zh = Messages{
	Name:   "中文",
	plural: pluralNone,

	Reminder:            "⏰ <b>%[2]s</b> 将在%[1]s后开始",
	InOneHour:           "1小时",
	Hours:               Plural{Other: "%d小时"},
	Minutes:             Plural{Other: "%d分钟"},
	HoursMinutes:        "%[1]s%[2]s",
	MainCardStarted:     "主赛开始了",
	PrelimsStarted:      "预赛开始了",
	EarlyPrelimsStarted: "早场预赛开始了",
	SegmentStarted:      "“%s”开始了",
	MainCard:            "主赛",
	Prelims:             "预赛",
	EarlyPrelims:        "早场预赛",
	MainEventStarting:   "🥊 今晚的头条主赛开始了！",
	FightResult:         "比赛结果",
	MainEventResult:     "头条主赛",
	EventFinished:       "✅ <b>%s</b> 已结束",
	MainCardResults:     "主赛结果：",
	Defeated:            "<b>%[1]s</b> 击败 %[2]s",
	NoWinner:            "无胜者",
	Round:               "第%d回合",
	TitleFight:          "冠军争夺战",
	Women:               "女子%s",
	Methods: map[string]string{
		"U Dec": "一致判定",
		"S Dec": "分歧判定",
		"M Dec": "多数判定",
		"Sub":   "降服",
		"DQ":    "取消资格",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "草量级",
		"Flyweight":         "蝇量级",
		"Bantamweight":      "雏量级",
		"Featherweight":     "羽量级",
		"Lightweight":       "轻量级",
		"Welterweight":      "次中量级",
		"Middleweight":      "中量级",
		"Light Heavyweight": "轻重量级",
		"Heavyweight":       "重量级",
		"Catchweight":       "协议体重",
	},
	DateLayout:  "1月2日 15:04 MST",
	TimeShownIn: "时间按 %s 显示。用 /tz 选择你的时区",

	Commands: Commands{
		Start: "订阅通知",
		Next:  "下一场赛事和对阵",
		Tz:    "时区",
		Lang:  "语言",
		Stop:  "取消订阅",
		Help:  "机器人能做什么",
	},
	Help: `我会推送 UFC 赛事通知：
• ⏰ 开赛前一小时，附完整对阵表；
• 🔔 预赛和主赛开始时；
• 🥊 头条主赛开打时；
• 🏁 每场比赛的结果；
• ✅ 赛事总结。

/next — 下一场赛事
/tz — 更改时区
/lang — 更改语言
/stop — 取消订阅
/start — 重新订阅`,
	SubscribeFailed:   "订阅失败，请稍后再试。",
	Subscribed:        "订阅成功！🥊",
	AlreadySubscribed: "你已经订阅了。/next — 下一场赛事。",
	UnsubscribeFailed: "取消订阅失败，请稍后再试。",
	Unsubscribed:      "已取消订阅。重新订阅 — /start。",
	TzPrompt: `🕒 请选择你的时区，赛事开始时间将按此时区显示。

列表中没有你的城市？发送 IANA 名称或相对 UTC 的时差：
<code>/tz Asia/Shanghai</code>
<code>/tz +8</code>`,
	TzCurrent:      "当前：<b>%s</b>",
	TzSet:          "时区：<b>%s</b>",
	TzSaved:        "🕒 时区：<b>%s</b>\n更改 — /tz",
	TzUnknown:      "无法识别该时区。示例：<code>/tz Asia/Shanghai</code>、<code>/tz +8</code>，或直接发送 /tz 从列表中选择。",
	SaveFailed:     "保存失败，请重试。",
	Saved:          "已保存",
	ScheduleFailed: "无法获取赛程，请稍后再试。",
	CardFailed:     "无法获取赛事对阵，请稍后再试。",
	LiveNow:        " — 正在进行！",
	NoEvents:       "赛程中暂无即将举行的赛事。",
	LangPrompt:     "🌐 请选择语言：",
	LangSet:        "🌐 语言：<b>%s</b>\n更改 — /lang",
	TzPresets: []TzPreset{
		{"北京", "Asia/Shanghai"},
		{"香港", "Asia/Hong_Kong"},
		{"台北", "Asia/Taipei"},
		{"新加坡", "Asia/Singapore"},
		{"吉隆坡", "Asia/Kuala_Lumpur"},
		{"东京", "Asia/Tokyo"},
		{"悉尼", "Australia/Sydney"},
		{"迪拜", "Asia/Dubai"},
		{"莫斯科", "Europe/Moscow"},
		{"伦敦", "Europe/London"},
		{"纽约", "America/New_York"},
		{"洛杉矶", "America/Los_Angeles"},
	},
}
