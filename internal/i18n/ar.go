package i18n

var ar = Messages{
	Name:   "العربية",
	plural: pluralAr,

	Reminder:  "⏰ يبدأ <b>%[2]s</b> بعد %[1]s",
	InOneHour: "ساعة",
	Hours: Plural{
		One: "ساعة", Two: "ساعتين", Few: "%d ساعات", Many: "%d ساعة", Other: "%d ساعة",
	},
	Minutes: Plural{
		One: "دقيقة", Two: "دقيقتين", Few: "%d دقائق", Many: "%d دقيقة", Other: "%d دقيقة",
	},
	HoursMinutes:        "%[1]s و%[2]s",
	MainCardStarted:     "بدأت البطاقة الرئيسية",
	PrelimsStarted:      "بدأت النزالات التمهيدية",
	EarlyPrelimsStarted: "بدأت النزالات التمهيدية المبكرة",
	SegmentStarted:      "بدأ «%s»",
	MainCard:            "البطاقة الرئيسية",
	Prelims:             "النزالات التمهيدية",
	EarlyPrelims:        "النزالات التمهيدية المبكرة",
	MainEventStarting:   "🥊 يبدأ الآن النزال الرئيسي للأمسية!",
	FightResult:         "نتيجة النزال",
	MainEventResult:     "النزال الرئيسي",
	EventFinished:       "✅ انتهى <b>%s</b>",
	MainCardResults:     "نتائج البطاقة الرئيسية:",
	Defeated:            "<b>%[1]s</b> فاز على %[2]s",
	NoWinner:            "دون فائز",
	Round:               "الجولة %d",
	TitleFight:          "نزال على اللقب",
	Women:               "%s للسيدات",
	Methods: map[string]string{
		"U Dec": "قرار بالإجماع",
		"S Dec": "قرار منقسم",
		"M Dec": "قرار بالأغلبية",
		"Sub":   "استسلام",
		"DQ":    "استبعاد",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "وزن القشة",
		"Flyweight":         "وزن الذبابة",
		"Bantamweight":      "وزن الديك",
		"Featherweight":     "وزن الريشة",
		"Lightweight":       "الوزن الخفيف",
		"Welterweight":      "وزن الويلتر",
		"Middleweight":      "الوزن المتوسط",
		"Light Heavyweight": "الوزن الثقيل الخفيف",
		"Heavyweight":       "الوزن الثقيل",
		"Catchweight":       "وزن متفق عليه",
	},
	DateLayout:  "02/01 15:04 MST",
	TimeShownIn: "الأوقات حسب %s. اختر منطقتك الزمنية عبر /tz",

	Commands: Commands{
		Start: "الاشتراك في الإشعارات",
		Next:  "الحدث القادم وبطاقة النزالات",
		Tz:    "المنطقة الزمنية",
		Lang:  "اللغة",
		Stop:  "إلغاء الاشتراك",
		Help:  "ماذا يفعل البوت",
	},
	Help: `أرسل إشعارات عن أحداث UFC:
• ⏰ قبل ساعة من بدء الحدث — مع بطاقة النزالات كاملة؛
• 🔔 عند بدء النزالات التمهيدية والبطاقة الرئيسية؛
• 🥊 عند بدء النزال الرئيسي؛
• 🏁 نتيجة كل نزال؛
• ✅ ملخص الحدث.

/next — الحدث القادم
/tz — تغيير المنطقة الزمنية
/lang — تغيير اللغة
/stop — إلغاء الاشتراك
/start — الاشتراك من جديد`,
	SubscribeFailed:   "تعذّر الاشتراك، حاول لاحقًا.",
	Subscribed:        "تم، أنت مشترك الآن! 🥊",
	AlreadySubscribed: "أنت مشترك بالفعل. /next — الحدث القادم.",
	UnsubscribeFailed: "تعذّر إلغاء الاشتراك، حاول لاحقًا.",
	Unsubscribed:      "تم إلغاء اشتراكك. للعودة — /start.",
	TzPrompt: `🕒 اختر منطقتك الزمنية — سأعرض بها مواعيد بدء الأحداث.

مدينتك غير موجودة؟ أرسل اسم IANA أو الفرق عن UTC:
<code>/tz Asia/Riyadh</code>
<code>/tz +3</code>`,
	TzCurrent:      "الحالية: <b>%s</b>",
	TzSet:          "المنطقة الزمنية: <b>%s</b>",
	TzSaved:        "🕒 المنطقة الزمنية: <b>%s</b>\nللتغيير — /tz",
	TzUnknown:      "منطقة زمنية غير معروفة. أمثلة: <code>/tz Asia/Riyadh</code>، <code>/tz +3</code>، أو أرسل /tz فقط للاختيار من القائمة.",
	SaveFailed:     "تعذّر الحفظ، حاول مرة أخرى.",
	Saved:          "تم الحفظ",
	ScheduleFailed: "تعذّر الحصول على الجدول، حاول لاحقًا.",
	CardFailed:     "تعذّر الحصول على بطاقة النزالات، حاول لاحقًا.",
	LiveNow:        " — يُقام الآن!",
	NoEvents:       "لا توجد أحداث قادمة في الجدول حاليًا.",
	LangPrompt:     "🌐 اختر اللغة:",
	LangSet:        "🌐 اللغة: <b>%s</b>\nللتغيير — /lang",
	TzPresets: []TzPreset{
		{"الرياض", "Asia/Riyadh"},
		{"دبي", "Asia/Dubai"},
		{"الدوحة", "Asia/Qatar"},
		{"الكويت", "Asia/Kuwait"},
		{"مسقط", "Asia/Muscat"},
		{"بغداد", "Asia/Baghdad"},
		{"عمّان", "Asia/Amman"},
		{"بيروت", "Asia/Beirut"},
		{"القاهرة", "Africa/Cairo"},
		{"الخرطوم", "Africa/Khartoum"},
		{"طرابلس", "Africa/Tripoli"},
		{"تونس", "Africa/Tunis"},
		{"الجزائر", "Africa/Algiers"},
		{"الدار البيضاء", "Africa/Casablanca"},
	},
}
