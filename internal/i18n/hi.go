package i18n

var hi = Messages{
	Name:   "हिन्दी",
	plural: pluralZeroOne,

	Reminder:            "⏰ <b>%[2]s</b> %[1]s में शुरू होगा",
	InOneHour:           "एक घंटे",
	Hours:               Plural{Other: "%d घंटे"},
	Minutes:             Plural{Other: "%d मिनट"},
	HoursMinutes:        "%[1]s %[2]s",
	MainCardStarted:     "मेन कार्ड शुरू हो गया",
	PrelimsStarted:      "प्रीलिम्स शुरू हो गए",
	EarlyPrelimsStarted: "अर्ली प्रीलिम्स शुरू हो गए",
	SegmentStarted:      "“%s” शुरू हो गया",
	MainCard:            "मेन कार्ड",
	Prelims:             "प्रीलिम्स",
	EarlyPrelims:        "अर्ली प्रीलिम्स",
	MainEventStarting:   "🥊 रात का मेन इवेंट शुरू हो रहा है!",
	FightResult:         "मुकाबले का नतीजा",
	MainEventResult:     "मेन इवेंट",
	EventFinished:       "✅ <b>%s</b> समाप्त हुआ",
	MainCardResults:     "मेन कार्ड के नतीजे:",
	Defeated:            "<b>%[1]s</b> ने %[2]s को हराया",
	NoWinner:            "कोई विजेता नहीं",
	Round:               "राउंड %d",
	TitleFight:          "टाइटल मुकाबला",
	Women:               "महिला %s",
	Methods: map[string]string{
		"U Dec": "सर्वसम्मत निर्णय",
		"S Dec": "विभाजित निर्णय",
		"M Dec": "बहुमत निर्णय",
		"Sub":   "सबमिशन",
		"DQ":    "अयोग्यता",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "स्ट्रॉवेट",
		"Flyweight":         "फ्लाइवेट",
		"Bantamweight":      "बैंटमवेट",
		"Featherweight":     "फेदरवेट",
		"Lightweight":       "लाइटवेट",
		"Welterweight":      "वेल्टरवेट",
		"Middleweight":      "मिडिलवेट",
		"Light Heavyweight": "लाइट हेवीवेट",
		"Heavyweight":       "हेवीवेट",
		"Catchweight":       "कैचवेट",
	},
	DateLayout:  "02/01 15:04 MST",
	TimeShownIn: "समय %s के अनुसार है। अपना टाइम ज़ोन चुनें — /tz",

	Commands: Commands{
		Start: "सूचनाओं के लिए सब्सक्राइब करें",
		Next:  "अगला इवेंट और फाइट कार्ड",
		Tz:    "टाइम ज़ोन",
		Lang:  "भाषा",
		Stop:  "अनसब्सक्राइब करें",
		Help:  "बॉट क्या कर सकता है",
	},
	Help: `मैं UFC इवेंट्स की सूचनाएँ भेजता हूँ:
• ⏰ इवेंट शुरू होने से एक घंटा पहले — पूरे फाइट कार्ड के साथ;
• 🔔 जब प्रीलिम्स और मेन कार्ड शुरू होते हैं;
• 🥊 जब मेन इवेंट शुरू होता है;
• 🏁 हर मुकाबले का नतीजा;
• ✅ इवेंट का सारांश।

/next — अगला इवेंट
/tz — टाइम ज़ोन बदलें
/lang — भाषा बदलें
/stop — अनसब्सक्राइब करें
/start — फिर से सब्सक्राइब करें`,
	SubscribeFailed:   "सब्सक्राइब नहीं हो सका, कृपया बाद में फिर कोशिश करें।",
	Subscribed:        "हो गया, आप सब्सक्राइब हो गए! 🥊",
	AlreadySubscribed: "आप पहले से सब्सक्राइब हैं। /next — अगला इवेंट।",
	UnsubscribeFailed: "अनसब्सक्राइब नहीं हो सका, कृपया बाद में फिर कोशिश करें।",
	Unsubscribed:      "आप अनसब्सक्राइब हो गए। वापस आने के लिए — /start।",
	TzPrompt: `🕒 अपना टाइम ज़ोन चुनें — इवेंट शुरू होने का समय मैं इसी में दिखाऊँगा।

आपका शहर सूची में नहीं है? IANA नाम या UTC से अंतर भेजें:
<code>/tz Asia/Kolkata</code>
<code>/tz +5:30</code>`,
	TzCurrent:      "अभी: <b>%s</b>",
	TzSet:          "टाइम ज़ोन: <b>%s</b>",
	TzSaved:        "🕒 टाइम ज़ोन: <b>%s</b>\nबदलने के लिए — /tz",
	TzUnknown:      "यह टाइम ज़ोन पहचाना नहीं गया। उदाहरण: <code>/tz Asia/Kolkata</code>, <code>/tz +5:30</code>, या सूची से चुनने के लिए सिर्फ़ /tz भेजें।",
	SaveFailed:     "सेव नहीं हो सका, फिर से कोशिश करें।",
	Saved:          "सेव हो गया",
	ScheduleFailed: "शेड्यूल नहीं मिल सका, कृपया बाद में फिर कोशिश करें।",
	CardFailed:     "फाइट कार्ड नहीं मिल सका, कृपया बाद में फिर कोशिश करें।",
	LiveNow:        " — अभी चल रहा है!",
	NoEvents:       "शेड्यूल में अभी कोई आगामी इवेंट नहीं है।",
	LangPrompt:     "🌐 भाषा चुनें:",
	LangSet:        "🌐 भाषा: <b>%s</b>\nबदलने के लिए — /lang",
	TzPresets: []TzPreset{
		{"भारत", "Asia/Kolkata"},
		{"नेपाल", "Asia/Kathmandu"},
		{"दुबई", "Asia/Dubai"},
		{"सिंगापुर", "Asia/Singapore"},
		{"लंदन", "Europe/London"},
		{"टोरंटो", "America/Toronto"},
		{"न्यूयॉर्क", "America/New_York"},
		{"लॉस एंजेलिस", "America/Los_Angeles"},
		{"सिडनी", "Australia/Sydney"},
	},
}
