package i18n

import (
	"fmt"
	"strings"
)

type Lang string

const (
	En Lang = "en"
	Zh Lang = "zh"
	Hi Lang = "hi"
	Es Lang = "es"
	Ar Lang = "ar"
	Fr Lang = "fr"
	Bn Lang = "bn"
	Pt Lang = "pt"
	Ru Lang = "ru"
	Id Lang = "id"
)

const Default = En

var All = []Lang{En, Zh, Hi, Es, Ar, Fr, Bn, Pt, Ru, Id}

var catalog = map[Lang]*Messages{
	En: &en, Zh: &zh, Hi: &hi, Es: &es, Ar: &ar,
	Fr: &fr, Bn: &bn, Pt: &pt, Ru: &ru, Id: &id,
}

func Parse(code string) (Lang, bool) {
	base := strings.ToLower(strings.TrimSpace(code))
	base, _, _ = strings.Cut(base, "-")
	base, _, _ = strings.Cut(base, "_")
	if base == "in" {
		base = "id"
	}
	l := Lang(base)
	_, ok := catalog[l]
	return l, ok
}

func Get(l Lang) *Messages {
	if m, ok := catalog[l]; ok {
		return m
	}
	return catalog[Default]
}

type TzPreset struct {
	Label string
	Name  string
}

type Commands struct {
	Start, Next, Tz, Lang, Stop, Help string
}

type Plural struct {
	One, Two, Few, Many, Other string
}

type pluralCategory int

const (
	other pluralCategory = iota
	one
	two
	few
	many
)

type Messages struct {
	Name   string
	plural func(n int) pluralCategory

	Reminder            string
	InOneHour           string
	Hours, Minutes      Plural
	HoursMinutes        string
	MainCardStarted     string
	PrelimsStarted      string
	EarlyPrelimsStarted string
	SegmentStarted      string
	MainCard            string
	Prelims             string
	EarlyPrelims        string
	MainEventStarting   string
	FightResult         string
	MainEventResult     string
	EventFinished       string
	MainCardResults     string
	Defeated            string
	NoWinner            string
	Round               string
	TitleFight          string
	Women               string
	Methods             map[string]string
	WeightClasses       map[string]string
	DateLayout          string
	TimeShownIn         string

	Commands          Commands
	Help              string
	SubscribeFailed   string
	Subscribed        string
	AlreadySubscribed string
	UnsubscribeFailed string
	Unsubscribed      string
	TzPrompt          string
	TzCurrent         string
	TzSet             string
	TzSaved           string
	TzUnknown         string
	SaveFailed        string
	Saved             string
	ScheduleFailed    string
	CardFailed        string
	LiveNow           string
	NoEvents          string
	LangPrompt        string
	LangSet           string
	TzPresets         []TzPreset
}

func (m *Messages) Count(p Plural, n int) string {
	var f string
	switch m.plural(n) {
	case one:
		f = p.One
	case two:
		f = p.Two
	case few:
		f = p.Few
	case many:
		f = p.Many
	}
	if f == "" {
		f = p.Other
	}
	if !strings.Contains(f, "%d") {
		return f
	}
	return fmt.Sprintf(f, n)
}

func pluralOne(n int) pluralCategory {
	if n == 1 {
		return one
	}
	return other
}

func pluralZeroOne(n int) pluralCategory {
	if n == 0 || n == 1 {
		return one
	}
	return other
}

func pluralNone(int) pluralCategory { return other }

func pluralRu(n int) pluralCategory {
	switch n10, n100 := n%10, n%100; {
	case n10 == 1 && n100 != 11:
		return one
	case n10 >= 2 && n10 <= 4 && (n100 < 12 || n100 > 14):
		return few
	default:
		return many
	}
}

func pluralAr(n int) pluralCategory {
	switch n100 := n % 100; {
	case n == 1:
		return one
	case n == 2:
		return two
	case n100 >= 3 && n100 <= 10:
		return few
	case n100 >= 11:
		return many
	default:
		return other
	}
}
