package i18n

var es = Messages{
	Name:   "Español",
	plural: pluralOne,

	Reminder:            "⏰ <b>%[2]s</b> empieza en %[1]s",
	InOneHour:           "una hora",
	Hours:               Plural{One: "%d hora", Other: "%d horas"},
	Minutes:             Plural{One: "%d minuto", Other: "%d minutos"},
	HoursMinutes:        "%[1]s y %[2]s",
	MainCardStarted:     "Ha empezado la cartelera principal",
	PrelimsStarted:      "Han empezado los preliminares",
	EarlyPrelimsStarted: "Han empezado los preliminares tempranos",
	SegmentStarted:      "Ha empezado «%s»",
	MainCard:            "cartelera principal",
	Prelims:             "preliminares",
	EarlyPrelims:        "preliminares tempranos",
	MainEventStarting:   "🥊 ¡Empieza la pelea estelar!",
	FightResult:         "Resultado de la pelea",
	MainEventResult:     "Pelea estelar",
	EventFinished:       "✅ <b>%s</b> ha terminado",
	MainCardResults:     "Resultados de la cartelera principal:",
	Defeated:            "<b>%[1]s</b> venció a %[2]s",
	NoWinner:            "sin ganador",
	Round:               "asalto %d",
	TitleFight:          "Pelea por el título",
	Women:               "%s femenino",
	Methods: map[string]string{
		"U Dec": "decisión unánime",
		"S Dec": "decisión dividida",
		"M Dec": "decisión mayoritaria",
		"Sub":   "sumisión",
		"DQ":    "descalificación",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "peso paja",
		"Flyweight":         "peso mosca",
		"Bantamweight":      "peso gallo",
		"Featherweight":     "peso pluma",
		"Lightweight":       "peso ligero",
		"Welterweight":      "peso wélter",
		"Middleweight":      "peso medio",
		"Light Heavyweight": "peso semipesado",
		"Heavyweight":       "peso pesado",
		"Catchweight":       "peso pactado",
	},
	DateLayout:  "02/01 15:04 MST",
	TimeShownIn: "Horario en %s. Elige tu zona horaria con /tz",

	Commands: Commands{
		Start: "Suscribirse a las notificaciones",
		Next:  "Próximo evento y cartelera",
		Tz:    "Zona horaria",
		Lang:  "Idioma",
		Stop:  "Cancelar la suscripción",
		Help:  "Qué hace el bot",
	},
	Help: `Te envío notificaciones sobre los eventos de UFC:
• ⏰ una hora antes del inicio, con la cartelera completa;
• 🔔 cuando empiezan los preliminares y la cartelera principal;
• 🥊 cuando empieza la pelea estelar;
• 🏁 el resultado de cada pelea;
• ✅ el resumen del evento.

/next — próximo evento
/tz — cambiar la zona horaria
/lang — cambiar el idioma
/stop — cancelar la suscripción
/start — volver a suscribirse`,
	SubscribeFailed:   "No se pudo completar la suscripción, inténtalo más tarde.",
	Subscribed:        "¡Listo, ya estás suscrito! 🥊",
	AlreadySubscribed: "Ya estás suscrito. /next — próximo evento.",
	UnsubscribeFailed: "No se pudo cancelar la suscripción, inténtalo más tarde.",
	Unsubscribed:      "Has cancelado la suscripción. Para volver — /start.",
	TzPrompt: `🕒 Elige tu zona horaria: en ella te mostraré la hora de inicio de los eventos.

¿No está tu ciudad? Envía un nombre IANA o la diferencia con UTC:
<code>/tz Europe/Madrid</code>
<code>/tz -5</code>`,
	TzCurrent:      "Actual: <b>%s</b>",
	TzSet:          "Zona horaria: <b>%s</b>",
	TzSaved:        "🕒 Zona horaria: <b>%s</b>\nCambiarla — /tz",
	TzUnknown:      "No conozco esa zona horaria. Ejemplos: <code>/tz Europe/Madrid</code>, <code>/tz -5</code>, o simplemente /tz para elegir de la lista.",
	SaveFailed:     "No se pudo guardar, inténtalo de nuevo.",
	Saved:          "Guardado",
	ScheduleFailed: "No se pudo obtener el calendario, inténtalo más tarde.",
	CardFailed:     "No se pudo obtener la cartelera, inténtalo más tarde.",
	LiveNow:        " — ¡en directo ahora!",
	NoEvents:       "Todavía no hay próximos eventos en el calendario.",
	LangPrompt:     "🌐 Elige un idioma:",
	LangSet:        "🌐 Idioma: <b>%s</b>\nCambiarlo — /lang",
	TzPresets: []TzPreset{
		{"Madrid", "Europe/Madrid"},
		{"Canarias", "Atlantic/Canary"},
		{"Ciudad de México", "America/Mexico_City"},
		{"Guatemala", "America/Guatemala"},
		{"Bogotá", "America/Bogota"},
		{"Lima", "America/Lima"},
		{"Caracas", "America/Caracas"},
		{"Santiago", "America/Santiago"},
		{"Buenos Aires", "America/Argentina/Buenos_Aires"},
		{"Montevideo", "America/Montevideo"},
		{"Nueva York", "America/New_York"},
		{"Los Ángeles", "America/Los_Angeles"},
	},
}
