package i18n

var bn = Messages{
	Name:   "বাংলা",
	plural: pluralZeroOne,

	Reminder:            "⏰ <b>%[2]s</b> শুরু হবে %[1]s পরে",
	InOneHour:           "এক ঘণ্টা",
	Hours:               Plural{Other: "%d ঘণ্টা"},
	Minutes:             Plural{Other: "%d মিনিট"},
	HoursMinutes:        "%[1]s %[2]s",
	MainCardStarted:     "মেইন কার্ড শুরু হয়েছে",
	PrelimsStarted:      "প্রিলিমস শুরু হয়েছে",
	EarlyPrelimsStarted: "আর্লি প্রিলিমস শুরু হয়েছে",
	SegmentStarted:      "“%s” শুরু হয়েছে",
	MainCard:            "মেইন কার্ড",
	Prelims:             "প্রিলিমস",
	EarlyPrelims:        "আর্লি প্রিলিমস",
	MainEventStarting:   "🥊 রাতের মেইন ইভেন্ট শুরু হচ্ছে!",
	FightResult:         "লড়াইয়ের ফলাফল",
	MainEventResult:     "মেইন ইভেন্ট",
	EventFinished:       "✅ <b>%s</b> শেষ হয়েছে",
	MainCardResults:     "মেইন কার্ডের ফলাফল:",
	Defeated:            "<b>%[1]s</b> %[2]s-কে হারিয়েছেন",
	NoWinner:            "কোনো বিজয়ী নেই",
	Round:               "রাউন্ড %d",
	TitleFight:          "টাইটেল ফাইট",
	Women:               "মহিলা %s",
	Methods: map[string]string{
		"U Dec": "সর্বসম্মত সিদ্ধান্ত",
		"S Dec": "বিভক্ত সিদ্ধান্ত",
		"M Dec": "সংখ্যাগরিষ্ঠ সিদ্ধান্ত",
		"Sub":   "সাবমিশন",
		"DQ":    "অযোগ্য ঘোষণা",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "স্ট্রওয়েট",
		"Flyweight":         "ফ্লাইওয়েট",
		"Bantamweight":      "ব্যান্টামওয়েট",
		"Featherweight":     "ফেদারওয়েট",
		"Lightweight":       "লাইটওয়েট",
		"Welterweight":      "ওয়েল্টারওয়েট",
		"Middleweight":      "মিডলওয়েট",
		"Light Heavyweight": "লাইট হেভিওয়েট",
		"Heavyweight":       "হেভিওয়েট",
		"Catchweight":       "ক্যাচওয়েট",
	},
	DateLayout:  "02/01 15:04 MST",
	TimeShownIn: "সময় দেখানো হয়েছে %s অনুযায়ী। নিজের টাইম জোন বেছে নিন — /tz",

	Commands: Commands{
		Start: "নোটিফিকেশন পেতে সাবস্ক্রাইব করুন",
		Next:  "পরের ইভেন্ট ও ফাইট কার্ড",
		Tz:    "টাইম জোন",
		Lang:  "ভাষা",
		Stop:  "আনসাবস্ক্রাইব করুন",
		Help:  "বট কী করতে পারে",
	},
	Help: `আমি UFC ইভেন্টের নোটিফিকেশন পাঠাই:
• ⏰ ইভেন্ট শুরুর এক ঘণ্টা আগে — পুরো ফাইট কার্ডসহ;
• 🔔 যখন প্রিলিমস ও মেইন কার্ড শুরু হয়;
• 🥊 যখন মেইন ইভেন্ট শুরু হয়;
• 🏁 প্রতিটি লড়াইয়ের ফলাফল;
• ✅ ইভেন্টের সারসংক্ষেপ।

/next — পরের ইভেন্ট
/tz — টাইম জোন বদলান
/lang — ভাষা বদলান
/stop — আনসাবস্ক্রাইব করুন
/start — আবার সাবস্ক্রাইব করুন`,
	SubscribeFailed:   "সাবস্ক্রাইব করা যায়নি, পরে আবার চেষ্টা করুন।",
	Subscribed:        "হয়ে গেছে, আপনি সাবস্ক্রাইব করেছেন! 🥊",
	AlreadySubscribed: "আপনি আগেই সাবস্ক্রাইব করেছেন। /next — পরের ইভেন্ট।",
	UnsubscribeFailed: "আনসাবস্ক্রাইব করা যায়নি, পরে আবার চেষ্টা করুন।",
	Unsubscribed:      "আপনি আনসাবস্ক্রাইব করেছেন। ফিরে আসতে — /start।",
	TzPrompt: `🕒 আপনার টাইম জোন বেছে নিন — ইভেন্ট শুরুর সময় আমি সেই অনুযায়ী দেখাব।

তালিকায় আপনার শহর নেই? IANA নাম বা UTC থেকে পার্থক্য পাঠান:
<code>/tz Asia/Dhaka</code>
<code>/tz +6</code>`,
	TzCurrent:      "বর্তমান: <b>%s</b>",
	TzSet:          "টাইম জোন: <b>%s</b>",
	TzSaved:        "🕒 টাইম জোন: <b>%s</b>\nবদলাতে — /tz",
	TzUnknown:      "এই টাইম জোন চিনতে পারিনি। উদাহরণ: <code>/tz Asia/Dhaka</code>, <code>/tz +6</code>, অথবা তালিকা থেকে বেছে নিতে শুধু /tz পাঠান।",
	SaveFailed:     "সেভ করা যায়নি, আবার চেষ্টা করুন।",
	Saved:          "সেভ হয়েছে",
	ScheduleFailed: "সময়সূচি পাওয়া যায়নি, পরে আবার চেষ্টা করুন।",
	CardFailed:     "ফাইট কার্ড পাওয়া যায়নি, পরে আবার চেষ্টা করুন।",
	LiveNow:        " — এখন চলছে!",
	NoEvents:       "সময়সূচিতে এখনো কোনো আসন্ন ইভেন্ট নেই।",
	LangPrompt:     "🌐 ভাষা বেছে নিন:",
	LangSet:        "🌐 ভাষা: <b>%s</b>\nবদলাতে — /lang",
	TzPresets: []TzPreset{
		{"ঢাকা", "Asia/Dhaka"},
		{"কলকাতা", "Asia/Kolkata"},
		{"দুবাই", "Asia/Dubai"},
		{"রিয়াদ", "Asia/Riyadh"},
		{"কুয়ালালামপুর", "Asia/Kuala_Lumpur"},
		{"সিঙ্গাপুর", "Asia/Singapore"},
		{"লন্ডন", "Europe/London"},
		{"টরন্টো", "America/Toronto"},
		{"নিউ ইয়র্ক", "America/New_York"},
		{"সিডনি", "Australia/Sydney"},
	},
}
