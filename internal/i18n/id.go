package i18n

var id = Messages{
	Name:   "Bahasa Indonesia",
	plural: pluralNone,

	Reminder:            "⏰ <b>%[2]s</b> dimulai dalam %[1]s",
	InOneHour:           "satu jam",
	Hours:               Plural{Other: "%d jam"},
	Minutes:             Plural{Other: "%d menit"},
	HoursMinutes:        "%[1]s %[2]s",
	MainCardStarted:     "Main card sudah dimulai",
	PrelimsStarted:      "Prelims sudah dimulai",
	EarlyPrelimsStarted: "Early prelims sudah dimulai",
	SegmentStarted:      "“%s” sudah dimulai",
	MainCard:            "main card",
	Prelims:             "prelims",
	EarlyPrelims:        "early prelims",
	MainEventStarting:   "🥊 Main event malam ini dimulai!",
	FightResult:         "Hasil pertarungan",
	MainEventResult:     "Main event",
	EventFinished:       "✅ <b>%s</b> telah selesai",
	MainCardResults:     "Hasil main card:",
	Defeated:            "<b>%[1]s</b> mengalahkan %[2]s",
	NoWinner:            "tanpa pemenang",
	Round:               "ronde %d",
	TitleFight:          "Perebutan sabuk juara",
	Women:               "%s putri",
	Methods: map[string]string{
		"U Dec": "keputusan bulat",
		"S Dec": "keputusan terbelah",
		"M Dec": "keputusan mayoritas",
		"Sub":   "submission",
		"DQ":    "diskualifikasi",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "kelas jerami",
		"Flyweight":         "kelas terbang",
		"Bantamweight":      "kelas bantam",
		"Featherweight":     "kelas bulu",
		"Lightweight":       "kelas ringan",
		"Welterweight":      "kelas welter",
		"Middleweight":      "kelas menengah",
		"Light Heavyweight": "kelas berat ringan",
		"Heavyweight":       "kelas berat",
		"Catchweight":       "catchweight",
	},
	DateLayout:  "02/01 15:04 MST",
	TimeShownIn: "Waktu ditampilkan dalam %s. Pilih zona waktumu dengan /tz",

	Commands: Commands{
		Start: "Berlangganan notifikasi",
		Next:  "Event berikutnya dan fight card",
		Tz:    "Zona waktu",
		Lang:  "Bahasa",
		Stop:  "Berhenti berlangganan",
		Help:  "Apa yang bisa dilakukan bot",
	},
	Help: `Saya mengirim notifikasi tentang event UFC:
• ⏰ satu jam sebelum event dimulai — dengan fight card lengkap;
• 🔔 saat prelims dan main card dimulai;
• 🥊 saat main event dimulai;
• 🏁 hasil setiap pertarungan;
• ✅ ringkasan event.

/next — event berikutnya
/tz — ganti zona waktu
/lang — ganti bahasa
/stop — berhenti berlangganan
/start — berlangganan lagi`,
	SubscribeFailed:   "Gagal berlangganan, coba lagi nanti.",
	Subscribed:        "Beres, kamu sudah berlangganan! 🥊",
	AlreadySubscribed: "Kamu sudah berlangganan. /next — event berikutnya.",
	UnsubscribeFailed: "Gagal berhenti berlangganan, coba lagi nanti.",
	Unsubscribed:      "Kamu sudah berhenti berlangganan. Untuk kembali — /start.",
	TzPrompt: `🕒 Pilih zona waktumu — waktu mulai event akan saya tampilkan dalam zona ini.

Kotamu tidak ada? Kirim nama IANA atau selisih dari UTC:
<code>/tz Asia/Jakarta</code>
<code>/tz +7</code>`,
	TzCurrent:      "Saat ini: <b>%s</b>",
	TzSet:          "Zona waktu: <b>%s</b>",
	TzSaved:        "🕒 Zona waktu: <b>%s</b>\nGanti — /tz",
	TzUnknown:      "Zona waktu tidak dikenal. Contoh: <code>/tz Asia/Jakarta</code>, <code>/tz +7</code>, atau kirim /tz saja untuk memilih dari daftar.",
	SaveFailed:     "Gagal menyimpan, coba lagi.",
	Saved:          "Tersimpan",
	ScheduleFailed: "Gagal mengambil jadwal, coba lagi nanti.",
	CardFailed:     "Gagal mengambil fight card, coba lagi nanti.",
	LiveNow:        " — sedang berlangsung!",
	NoEvents:       "Belum ada event mendatang di jadwal.",
	LangPrompt:     "🌐 Pilih bahasa:",
	LangSet:        "🌐 Bahasa: <b>%s</b>\nGanti — /lang",
	TzPresets: []TzPreset{
		{"Jakarta · WIB", "Asia/Jakarta"},
		{"Makassar · WITA", "Asia/Makassar"},
		{"Jayapura · WIT", "Asia/Jayapura"},
		{"Singapura", "Asia/Singapore"},
		{"Kuala Lumpur", "Asia/Kuala_Lumpur"},
		{"Mekkah", "Asia/Riyadh"},
		{"Dubai", "Asia/Dubai"},
		{"London", "Europe/London"},
		{"New York", "America/New_York"},
		{"Sydney", "Australia/Sydney"},
	},
}
