package i18n

var pt = Messages{
	Name:   "Português",
	plural: pluralZeroOne,

	Reminder:            "⏰ <b>%[2]s</b> começa em %[1]s",
	InOneHour:           "uma hora",
	Hours:               Plural{One: "%d hora", Other: "%d horas"},
	Minutes:             Plural{One: "%d minuto", Other: "%d minutos"},
	HoursMinutes:        "%[1]s e %[2]s",
	MainCardStarted:     "Começou o card principal",
	PrelimsStarted:      "Começaram as preliminares",
	EarlyPrelimsStarted: "Começaram as preliminares iniciais",
	SegmentStarted:      "Começou “%s”",
	MainCard:            "card principal",
	Prelims:             "preliminares",
	EarlyPrelims:        "preliminares iniciais",
	MainEventStarting:   "🥊 Vai começar a luta principal da noite!",
	FightResult:         "Resultado da luta",
	MainEventResult:     "Luta principal",
	EventFinished:       "✅ <b>%s</b> terminou",
	MainCardResults:     "Resultados do card principal:",
	Defeated:            "<b>%[1]s</b> venceu %[2]s",
	NoWinner:            "sem vencedor",
	Round:               "%dº round",
	TitleFight:          "Disputa de cinturão",
	Women:               "%s feminino",
	Methods: map[string]string{
		"U Dec": "decisão unânime",
		"S Dec": "decisão dividida",
		"M Dec": "decisão majoritária",
		"Sub":   "finalização",
		"DQ":    "desclassificação",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "peso palha",
		"Flyweight":         "peso mosca",
		"Bantamweight":      "peso galo",
		"Featherweight":     "peso pena",
		"Lightweight":       "peso leve",
		"Welterweight":      "peso meio-médio",
		"Middleweight":      "peso médio",
		"Light Heavyweight": "peso meio-pesado",
		"Heavyweight":       "peso pesado",
		"Catchweight":       "peso casado",
	},
	DateLayout:  "02/01 15:04 MST",
	TimeShownIn: "Horários em %s. Escolha seu fuso horário com /tz",

	Commands: Commands{
		Start: "Assinar as notificações",
		Next:  "Próximo evento e card",
		Tz:    "Fuso horário",
		Lang:  "Idioma",
		Stop:  "Cancelar a assinatura",
		Help:  "O que o bot faz",
	},
	Help: `Eu envio notificações sobre os eventos do UFC:
• ⏰ uma hora antes do início, com o card completo;
• 🔔 quando começam as preliminares e o card principal;
• 🥊 quando começa a luta principal;
• 🏁 o resultado de cada luta;
• ✅ o resumo do evento.

/next — próximo evento
/tz — mudar o fuso horário
/lang — mudar o idioma
/stop — cancelar a assinatura
/start — assinar novamente`,
	SubscribeFailed:   "Não foi possível assinar, tente novamente mais tarde.",
	Subscribed:        "Pronto, você está inscrito! 🥊",
	AlreadySubscribed: "Você já está inscrito. /next — próximo evento.",
	UnsubscribeFailed: "Não foi possível cancelar a assinatura, tente novamente mais tarde.",
	Unsubscribed:      "Assinatura cancelada. Para voltar — /start.",
	TzPrompt: `🕒 Escolha seu fuso horário — vou mostrar nele o horário de início dos eventos.

Sua cidade não está na lista? Envie um nome IANA ou a diferença em relação ao UTC:
<code>/tz America/Sao_Paulo</code>
<code>/tz -3</code>`,
	TzCurrent:      "Atual: <b>%s</b>",
	TzSet:          "Fuso horário: <b>%s</b>",
	TzSaved:        "🕒 Fuso horário: <b>%s</b>\nAlterar — /tz",
	TzUnknown:      "Fuso horário desconhecido. Exemplos: <code>/tz America/Sao_Paulo</code>, <code>/tz -3</code>, ou apenas /tz para escolher da lista.",
	SaveFailed:     "Não foi possível salvar, tente novamente.",
	Saved:          "Salvo",
	ScheduleFailed: "Não foi possível obter a programação, tente novamente mais tarde.",
	CardFailed:     "Não foi possível obter o card do evento, tente novamente mais tarde.",
	LiveNow:        " — acontecendo agora!",
	NoEvents:       "Ainda não há próximos eventos na programação.",
	LangPrompt:     "🌐 Escolha um idioma:",
	LangSet:        "🌐 Idioma: <b>%s</b>\nAlterar — /lang",
	TzPresets: []TzPreset{
		{"Brasília / São Paulo", "America/Sao_Paulo"},
		{"Manaus", "America/Manaus"},
		{"Cuiabá", "America/Cuiaba"},
		{"Rio Branco", "America/Rio_Branco"},
		{"Fernando de Noronha", "America/Noronha"},
		{"Lisboa", "Europe/Lisbon"},
		{"Açores", "Atlantic/Azores"},
		{"Luanda", "Africa/Luanda"},
		{"Maputo", "Africa/Maputo"},
		{"Nova York", "America/New_York"},
		{"Los Angeles", "America/Los_Angeles"},
	},
}
