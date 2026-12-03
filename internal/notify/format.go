package notify

import (
	"fmt"
	"html"
	"strings"
	"time"

	"dana_black_bot/internal/i18n"
	"dana_black_bot/internal/ufc"
)

func (r Rules) reminderText(ev ufc.Event, until time.Duration, loc *time.Location, m *i18n.Messages) string {
	return fmt.Sprintf(m.Reminder, humanDuration(until, m), esc(ev.Name)) + "\n\n" + r.cardText(ev, loc, m)
}

func (r Rules) segmentStartText(ev ufc.Event, s ufc.Segment, m *i18n.Messages) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🔔 %s: <b>%s</b>\n\n", esc(startedPhrase(s, m)), esc(ev.Name))
	writeFights(&b, s, m)
	return b.String()
}

func (r Rules) mainEventText(f ufc.Fight, m *i18n.Messages) string {
	return fmt.Sprintf("%s\n<b>%s</b> vs <b>%s</b>\n%s",
		m.MainEventStarting, esc(f.Red.Name), esc(f.Blue.Name), esc(fightSubtitle(f, m)))
}

func (r Rules) resultText(s ufc.Segment, f ufc.Fight, m *i18n.Messages) string {
	var b strings.Builder
	label := m.FightResult
	if s.Key == ufc.SegmentMain && f.Order == 1 {
		label = m.MainEventResult
	}
	fmt.Fprintf(&b, "🏁 %s · %s\n", label, esc(segmentName(s, m)))
	b.WriteString(resultLine(f, m))
	if sub := fightSubtitle(f, m); sub != "" {
		fmt.Fprintf(&b, "\n<i>%s</i>", esc(sub))
	}
	return b.String()
}

func (r Rules) finishedText(ev ufc.Event, m *i18n.Messages) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf(m.EventFinished, esc(ev.Name)))
	b.WriteString("\n")
	if s, ok := ev.Segment(ufc.SegmentMain); ok {
		b.WriteString("\n" + m.MainCardResults + "\n")
		for _, f := range s.Fights {
			b.WriteString("• ")
			b.WriteString(resultLine(f, m))
			b.WriteString("\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func (r Rules) CardText(ev ufc.Event, loc *time.Location, lang i18n.Lang) string {
	return r.cardText(ev, loc, i18n.Get(lang))
}

func (r Rules) cardText(ev ufc.Event, loc *time.Location, m *i18n.Messages) string {
	var b strings.Builder
	show := r.loc(loc)
	for i := len(ev.Segments) - 1; i >= 0; i-- {
		s := ev.Segments[i]
		fmt.Fprintf(&b, "<b>%s</b>", esc(capitalize(segmentName(s, m))))
		if !s.Start.IsZero() {
			fmt.Fprintf(&b, " — %s", s.Start.In(show).Format(m.DateLayout))
		}
		b.WriteString("\n")
		writeFights(&b, s, m)
		b.WriteString("\n")
	}
	text := strings.TrimRight(b.String(), "\n")
	if loc == nil {
		text += "\n\n<i>" + fmt.Sprintf(m.TimeShownIn, esc(show.String())) + "</i>"
	}
	return text
}

func (r Rules) loc(loc *time.Location) *time.Location {
	switch {
	case loc != nil:
		return loc
	case r.Loc != nil:
		return r.Loc
	}
	return time.UTC
}

func writeFights(b *strings.Builder, s ufc.Segment, m *i18n.Messages) {
	for _, f := range s.Fights {
		fmt.Fprintf(b, "• %s vs %s", esc(f.Red.Name), esc(f.Blue.Name))
		if wc := weightClass(f.WeightClass, m); wc != "" {
			fmt.Fprintf(b, " <i>(%s)</i>", esc(wc))
		}
		b.WriteString("\n")
	}
}

func resultLine(f ufc.Fight, m *i18n.Messages) string {
	method := methodText(f, m)
	switch f.Winner {
	case 1, 2:
		winner, loser := f.Red, f.Blue
		if f.Winner == 2 {
			winner, loser = f.Blue, f.Red
		}
		s := fmt.Sprintf(m.Defeated, esc(winner.Name), esc(loser.Name))
		if method != "" {
			s += " — " + esc(method)
		}
		return s
	default:
		s := fmt.Sprintf("%s vs %s", esc(f.Red.Name), esc(f.Blue.Name))
		if f.State != ufc.StatePost {
			return s
		}
		if method == "" {
			method = m.NoWinner
		}
		return s + " — " + esc(method)
	}
}

func methodText(f ufc.Fight, m *i18n.Messages) string {
	if f.Method == "" {
		return ""
	}
	parts := []string{methodName(f.Method, m)}
	if f.MethodDetail != "" && !strings.EqualFold(f.MethodDetail, f.Method) {
		parts[0] += " (" + f.MethodDetail + ")"
	}

	if f.Round > 0 && !strings.Contains(f.Method, "Dec") {
		r := fmt.Sprintf(m.Round, f.Round)
		if f.Clock != "" && f.Clock != "-" {
			r += ", " + f.Clock
		}
		parts = append(parts, r)
	}
	return strings.Join(parts, ", ")
}

func fightSubtitle(f ufc.Fight, m *i18n.Messages) string {
	wc := weightClass(f.WeightClass, m)
	if strings.Contains(f.Note, "Title") || strings.Contains(f.Note, "Championship") {
		if wc == "" {
			return m.TitleFight
		}
		return m.TitleFight + " · " + wc
	}
	return wc
}

func startedPhrase(s ufc.Segment, m *i18n.Messages) string {
	switch s.Key {
	case ufc.SegmentMain:
		return m.MainCardStarted
	case ufc.SegmentPrelims:
		return m.PrelimsStarted
	case ufc.SegmentEarlyPrelims:
		return m.EarlyPrelimsStarted
	default:
		return fmt.Sprintf(m.SegmentStarted, s.Name)
	}
}

func segmentName(s ufc.Segment, m *i18n.Messages) string {
	switch s.Key {
	case ufc.SegmentMain:
		return m.MainCard
	case ufc.SegmentPrelims:
		return m.Prelims
	case ufc.SegmentEarlyPrelims:
		return m.EarlyPrelims
	default:
		return s.Name
	}
}

func methodName(method string, m *i18n.Messages) string {
	if t, ok := m.Methods[method]; ok {
		return t
	}
	return method
}

func weightClass(wc string, m *i18n.Messages) string {
	women := false
	base := wc
	if rest, ok := strings.CutPrefix(wc, "Women's "); ok {
		women, base = true, rest
	}
	t, ok := m.WeightClasses[base]
	if !ok {
		return wc
	}
	if women {
		return fmt.Sprintf(m.Women, t)
	}
	return t
}

func humanDuration(d time.Duration, m *i18n.Messages) string {
	total := int((d + 30*time.Second) / time.Minute)
	if total < 1 {
		total = 1
	}
	h, mins := total/60, total%60
	switch {
	case h > 0 && mins > 0:
		return fmt.Sprintf(m.HoursMinutes, m.Count(m.Hours, h), m.Count(m.Minutes, mins))
	case h == 1:
		return m.InOneHour
	case h > 0:
		return m.Count(m.Hours, h)
	default:
		return m.Count(m.Minutes, mins)
	}
}

func capitalize(s string) string {
	for i, r := range s {
		return strings.ToUpper(string(r)) + s[i+len(string(r)):]
	}
	return s
}

func esc(s string) string { return html.EscapeString(s) }
