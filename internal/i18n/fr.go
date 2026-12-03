package i18n

var fr = Messages{
	Name:   "Français",
	plural: pluralZeroOne,

	Reminder:            "⏰ <b>%[2]s</b> commence dans %[1]s",
	InOneHour:           "une heure",
	Hours:               Plural{One: "%d heure", Other: "%d heures"},
	Minutes:             Plural{One: "%d minute", Other: "%d minutes"},
	HoursMinutes:        "%[1]s %[2]s",
	MainCardStarted:     "La carte principale a commencé",
	PrelimsStarted:      "Les préliminaires ont commencé",
	EarlyPrelimsStarted: "Les premiers préliminaires ont commencé",
	SegmentStarted:      "« %s » a commencé",
	MainCard:            "carte principale",
	Prelims:             "préliminaires",
	EarlyPrelims:        "premiers préliminaires",
	MainEventStarting:   "🥊 Le combat principal de la soirée commence !",
	FightResult:         "Résultat du combat",
	MainEventResult:     "Combat principal",
	EventFinished:       "✅ <b>%s</b> est terminé",
	MainCardResults:     "Résultats de la carte principale :",
	Defeated:            "<b>%[1]s</b> bat %[2]s",
	NoWinner:            "sans vainqueur",
	Round:               "round %d",
	TitleFight:          "Combat pour le titre",
	Women:               "%s féminin",
	Methods: map[string]string{
		"U Dec": "décision unanime",
		"S Dec": "décision partagée",
		"M Dec": "décision majoritaire",
		"Sub":   "soumission",
		"DQ":    "disqualification",
	},
	WeightClasses: map[string]string{
		"Strawweight":       "poids paille",
		"Flyweight":         "poids mouche",
		"Bantamweight":      "poids coq",
		"Featherweight":     "poids plume",
		"Lightweight":       "poids léger",
		"Welterweight":      "poids mi-moyen",
		"Middleweight":      "poids moyen",
		"Light Heavyweight": "poids mi-lourd",
		"Heavyweight":       "poids lourd",
		"Catchweight":       "poids négocié",
	},
	DateLayout:  "02/01 15:04 MST",
	TimeShownIn: "Heures indiquées en %s. Choisissez votre fuseau horaire avec /tz",

	Commands: Commands{
		Start: "S’abonner aux notifications",
		Next:  "Prochain événement et carte",
		Tz:    "Fuseau horaire",
		Lang:  "Langue",
		Stop:  "Se désabonner",
		Help:  "Ce que fait le bot",
	},
	Help: `J’envoie des notifications sur les événements UFC :
• ⏰ une heure avant le début, avec la carte complète ;
• 🔔 au début des préliminaires et de la carte principale ;
• 🥊 au début du combat principal ;
• 🏁 le résultat de chaque combat ;
• ✅ le bilan de l’événement.

/next — prochain événement
/tz — changer de fuseau horaire
/lang — changer de langue
/stop — se désabonner
/start — se réabonner`,
	SubscribeFailed:   "Impossible de s’abonner, réessayez plus tard.",
	Subscribed:        "C’est fait, vous êtes abonné ! 🥊",
	AlreadySubscribed: "Vous êtes déjà abonné. /next — prochain événement.",
	UnsubscribeFailed: "Impossible de se désabonner, réessayez plus tard.",
	Unsubscribed:      "Vous êtes désabonné. Pour revenir — /start.",
	TzPrompt: `🕒 Choisissez votre fuseau horaire — j’y afficherai l’heure de début des événements.

Votre ville n’est pas dans la liste ? Envoyez un nom IANA ou un décalage par rapport à UTC :
<code>/tz Europe/Paris</code>
<code>/tz -5</code>`,
	TzCurrent:      "Actuel : <b>%s</b>",
	TzSet:          "Fuseau horaire : <b>%s</b>",
	TzSaved:        "🕒 Fuseau horaire : <b>%s</b>\nLe changer — /tz",
	TzUnknown:      "Fuseau horaire inconnu. Exemples : <code>/tz Europe/Paris</code>, <code>/tz -5</code>, ou simplement /tz pour choisir dans la liste.",
	SaveFailed:     "Impossible d’enregistrer, réessayez.",
	Saved:          "Enregistré",
	ScheduleFailed: "Impossible d’obtenir le calendrier, réessayez plus tard.",
	CardFailed:     "Impossible d’obtenir la carte de l’événement, réessayez plus tard.",
	LiveNow:        " — en direct !",
	NoEvents:       "Aucun événement à venir dans le calendrier pour l’instant.",
	LangPrompt:     "🌐 Choisissez une langue :",
	LangSet:        "🌐 Langue : <b>%s</b>\nLa changer — /lang",
	TzPresets: []TzPreset{
		{"Paris", "Europe/Paris"},
		{"Bruxelles", "Europe/Brussels"},
		{"Genève", "Europe/Zurich"},
		{"Montréal", "America/Toronto"},
		{"Casablanca", "Africa/Casablanca"},
		{"Alger", "Africa/Algiers"},
		{"Tunis", "Africa/Tunis"},
		{"Dakar", "Africa/Dakar"},
		{"Abidjan", "Africa/Abidjan"},
		{"Kinshasa", "Africa/Kinshasa"},
		{"La Réunion", "Indian/Reunion"},
		{"Martinique", "America/Martinique"},
		{"Tahiti", "Pacific/Tahiti"},
		{"Nouméa", "Pacific/Noumea"},
	},
}
