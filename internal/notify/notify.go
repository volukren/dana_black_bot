package notify

import (
	"fmt"
	"time"

	"dana_black_bot/internal/i18n"
	"dana_black_bot/internal/ufc"
)

type Kind string

const (
	KindReminder     Kind = "reminder"
	KindSegmentStart Kind = "segment"
	KindMainEvent    Kind = "mainevent"
	KindResult       Kind = "result"
	KindFinished     Kind = "finished"
)

type Notification struct {
	Key    string
	Kind   Kind
	render func(loc *time.Location, m *i18n.Messages) string
}

func (n Notification) Text(loc *time.Location, lang i18n.Lang) string {
	return n.render(loc, i18n.Get(lang))
}

type Rules struct {
	ReminderLead time.Duration
	Loc          *time.Location
}

func FinishedKey(eventID string) string { return "finished:" + eventID }

func (r Rules) Evaluate(ev ufc.Event, now time.Time) []Notification {
	var out []Notification

	anyStarted := false
	for _, s := range ev.Segments {
		if s.Started() {
			anyStarted = true
			break
		}
	}

	if !anyStarted && !now.Before(ev.Start.Add(-r.ReminderLead)) && now.Before(ev.Start) {
		out = append(out, Notification{
			Key:  "reminder:" + ev.ID,
			Kind: KindReminder,
			render: func(loc *time.Location, m *i18n.Messages) string {
				return r.reminderText(ev, ev.Start.Sub(now), loc, m)
			},
		})
	}

	for _, s := range ev.Segments {
		if s.Started() {
			out = append(out, Notification{
				Key:    fmt.Sprintf("segment:%s:%s", ev.ID, s.Key),
				Kind:   KindSegmentStart,
				render: func(_ *time.Location, m *i18n.Messages) string { return r.segmentStartText(ev, s, m) },
			})
		}

		for i := len(s.Fights) - 1; i >= 0; i-- {
			f := s.Fights[i]
			if f.State == ufc.StatePost && (f.Winner != 0 || f.Method != "") {
				out = append(out, Notification{
					Key:    "result:" + f.ID,
					Kind:   KindResult,
					render: func(_ *time.Location, m *i18n.Messages) string { return r.resultText(s, f, m) },
				})
			}
		}
		if s.Key == ufc.SegmentMain {
			if f, ok := s.MainFight(); ok && f.State == ufc.StateIn {
				out = append(out, Notification{
					Key:    "mainevent:" + f.ID,
					Kind:   KindMainEvent,
					render: func(_ *time.Location, m *i18n.Messages) string { return r.mainEventText(f, m) },
				})
			}
		}
	}

	if ev.Finished() {
		out = append(out, Notification{
			Key:    FinishedKey(ev.ID),
			Kind:   KindFinished,
			render: func(_ *time.Location, m *i18n.Messages) string { return r.finishedText(ev, m) },
		})
	}
	return out
}
