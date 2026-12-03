package notify

import (
	"strings"
	"testing"
	"time"

	"dana_black_bot/internal/i18n"
	"dana_black_bot/internal/ufc"
)

var start = time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC)

func testEvent() ufc.Event {
	return ufc.Event{
		ID:    "e1",
		Name:  "UFC Fight Night: A vs B",
		Start: start,
		Segments: []ufc.Segment{
			{Key: ufc.SegmentPrelims, Name: "Prelims", Start: start, Fights: []ufc.Fight{
				{ID: "p1", Order: 1, WeightClass: "Lightweight", Red: ufc.Fighter{Name: "P1 Red"}, Blue: ufc.Fighter{Name: "P1 Blue"}},
				{ID: "p2", Order: 2, WeightClass: "Women's Strawweight", Red: ufc.Fighter{Name: "P2 Red"}, Blue: ufc.Fighter{Name: "P2 Blue"}},
			}},
			{Key: ufc.SegmentMain, Name: "Main Card", Start: start.Add(3 * time.Hour), Fights: []ufc.Fight{
				{ID: "m1", Order: 1, WeightClass: "Middleweight", Red: ufc.Fighter{Name: "Adesanya"}, Blue: ufc.Fighter{Name: "Magomedov"}},
				{ID: "m2", Order: 2, WeightClass: "Welterweight", Red: ufc.Fighter{Name: "M2 Red"}, Blue: ufc.Fighter{Name: "M2 Blue"}},
			}},
		},
	}
}

func setFight(ev *ufc.Event, id string, fn func(*ufc.Fight)) {
	for si := range ev.Segments {
		for fi := range ev.Segments[si].Fights {
			if ev.Segments[si].Fights[fi].ID == id {
				fn(&ev.Segments[si].Fights[fi])
			}
		}
	}
}

func keys(ns []Notification) string {
	var k []string
	for _, n := range ns {
		k = append(k, n.Key)
	}
	return strings.Join(k, ",")
}

var rules = Rules{ReminderLead: time.Hour, Loc: time.UTC}

func TestReminderWindow(t *testing.T) {
	ev := testEvent()
	cases := []struct {
		now  time.Time
		want string
	}{
		{start.Add(-2 * time.Hour), ""},
		{start.Add(-time.Hour), "reminder:e1"},
		{start.Add(-10 * time.Minute), "reminder:e1"},
		{start.Add(time.Minute), ""},
	}
	for _, c := range cases {
		if got := keys(rules.Evaluate(ev, c.now)); got != c.want {
			t.Errorf("at %v: got %q, want %q", c.now, got, c.want)
		}
	}
	ns := rules.Evaluate(ev, start.Add(-time.Hour))
	if txt := ns[0].Text(nil, i18n.Ru); !strings.Contains(txt, "Через час") || !strings.Contains(txt, "Adesanya vs Magomedov") ||
		!strings.Contains(txt, "минимальный вес (жен.)") {
		t.Errorf("reminder text:\n%s", txt)
	}
}

func TestEventProgress(t *testing.T) {
	ev := testEvent()
	now := start.Add(10 * time.Minute)

	setFight(&ev, "p2", func(f *ufc.Fight) { f.State = ufc.StateIn })
	if got := keys(rules.Evaluate(ev, now)); got != "segment:e1:prelims" {
		t.Fatalf("got %q", got)
	}

	setFight(&ev, "p2", func(f *ufc.Fight) {
		f.State, f.Winner, f.Method, f.MethodDetail, f.Round, f.Clock = ufc.StatePost, 2, "Sub", "Rear Naked Choke", 1, "3:12"
	})
	ns := rules.Evaluate(ev, now)
	if got := keys(ns); got != "segment:e1:prelims,result:p2" {
		t.Fatalf("got %q", got)
	}
	if txt := ns[1].Text(nil, i18n.Ru); !strings.Contains(txt, "<b>P2 Blue</b> победил(а) P2 Red — сабмишн (Rear Naked Choke), 1-й раунд, 3:12") {
		t.Errorf("result text: %s", txt)
	}

	setFight(&ev, "p1", func(f *ufc.Fight) { f.State, f.Winner, f.Method, f.Round = ufc.StatePost, 1, "U Dec", 3 })
	setFight(&ev, "m2", func(f *ufc.Fight) { f.State, f.Winner, f.Method, f.Round = ufc.StatePost, 1, "KO/TKO", 1 })
	setFight(&ev, "m1", func(f *ufc.Fight) { f.State = ufc.StateIn })
	want := "segment:e1:prelims,result:p2,result:p1,segment:e1:main,result:m2,mainevent:m1"
	if got := keys(rules.Evaluate(ev, now)); got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}

	setFight(&ev, "m1", func(f *ufc.Fight) { f.State, f.Method, f.Round = ufc.StatePost, "Draw", 5 })
	ns = rules.Evaluate(ev, now)
	last := ns[len(ns)-1]
	if last.Kind != KindFinished || !ev.Finished() {
		t.Fatalf("expected finished notification, got %q", keys(ns))
	}
	if !strings.Contains(last.Text(nil, i18n.Ru), "Adesanya vs Magomedov — Draw") {
		t.Errorf("finished text:\n%s", last.Text(nil, i18n.Ru))
	}
	for _, n := range ns {
		if n.Kind == KindMainEvent {
			t.Error("main event start must not fire after the fight is over")
		}
	}
}

func TestHumanDuration(t *testing.T) {
	cases := map[time.Duration]string{
		time.Hour:                       "час",
		59*time.Minute + 50*time.Second: "час",
		45 * time.Minute:                "45 минут",
		21 * time.Minute:                "21 минуту",
		2 * time.Minute:                 "2 минуты",
		90 * time.Minute:                "1 час 30 минут",
		3 * time.Hour:                   "3 часа",
	}
	for d, want := range cases {
		if got := humanDuration(d, i18n.Get(i18n.Ru)); got != want {
			t.Errorf("%v: got %q, want %q", d, got, want)
		}
	}
}

func TestEscapesHTML(t *testing.T) {
	ev := testEvent()
	ev.Name = "UFC <script>"
	txt := rules.Evaluate(ev, start.Add(-time.Hour))[0].Text(nil, i18n.Ru)
	if strings.Contains(txt, "<script>") {
		t.Errorf("unescaped: %s", txt)
	}
}

func TestReminderUsesGivenLocation(t *testing.T) {
	ev := testEvent()
	n := rules.Evaluate(ev, start.Add(-time.Hour))[0]
	msk, _ := time.LoadLocation("Europe/Moscow")
	if txt := n.Text(msk, i18n.Ru); !strings.Contains(txt, "05.12 18:00 MSK") || strings.Contains(txt, "/tz") {
		t.Errorf("chosen zone:\n%s", txt)
	}
	if txt := n.Text(nil, i18n.Ru); !strings.Contains(txt, "05.12 15:00 UTC") || !strings.Contains(txt, "Время указано по UTC. Выбрать свой часовой пояс — /tz") {
		t.Errorf("default zone must show /tz hint:\n%s", txt)
	}
}

func TestOtherLanguages(t *testing.T) {
	ev := testEvent()
	setFight(&ev, "p2", func(f *ufc.Fight) {
		f.State, f.Winner, f.Method, f.MethodDetail, f.Round, f.Clock = ufc.StatePost, 2, "Sub", "Rear Naked Choke", 1, "3:12"
	})
	remind := Rules{ReminderLead: 2 * time.Hour, Loc: time.UTC}.Evaluate(testEvent(), start.Add(-90*time.Minute))
	results := rules.Evaluate(ev, start.Add(10*time.Minute))

	if txt := remind[0].Text(nil, i18n.En); !strings.Contains(txt, "starts in 1 hour 30 minutes") ||
		!strings.Contains(txt, "Women&#39;s Strawweight") || !strings.Contains(txt, "Dec 5, 15:00 UTC") ||
		!strings.Contains(txt, "Choose your time zone with /tz") {
		t.Errorf("en reminder:\n%s", txt)
	}
	if txt := results[1].Text(nil, i18n.En); !strings.Contains(txt, "<b>P2 Blue</b> def. P2 Red — submission (Rear Naked Choke), round 1, 3:12") {
		t.Errorf("en result:\n%s", txt)
	}
	if txt := results[1].Text(nil, i18n.Es); !strings.Contains(txt, "<b>P2 Blue</b> venció a P2 Red — sumisión") ||
		!strings.Contains(txt, "peso paja femenino") {
		t.Errorf("es result:\n%s", txt)
	}

	ev = testEvent()
	setFight(&ev, "p1", func(f *ufc.Fight) { f.State, f.Winner, f.Method, f.Round = ufc.StatePost, 1, "U Dec", 3 })
	setFight(&ev, "p2", func(f *ufc.Fight) { f.State, f.Winner, f.Method, f.Round = ufc.StatePost, 2, "Sub", 1 })
	setFight(&ev, "m2", func(f *ufc.Fight) { f.State, f.Winner, f.Method, f.Round = ufc.StatePost, 1, "KO/TKO", 1 })
	setFight(&ev, "m1", func(f *ufc.Fight) { f.State, f.Note = ufc.StateIn, "UFC Middleweight Title" })
	all := append(rules.Evaluate(testEvent(), start.Add(-time.Hour)), rules.Evaluate(ev, start.Add(time.Hour))...)
	setFight(&ev, "m1", func(f *ufc.Fight) { f.State, f.Winner, f.Method = ufc.StatePost, 1, "S Dec" })
	all = append(all, rules.Evaluate(ev, start.Add(time.Hour))...)
	for _, lang := range i18n.All {
		for _, n := range all {
			if txt := n.Text(nil, lang); strings.Contains(txt, "%!") {
				t.Errorf("%s %s:\n%s", lang, n.Key, txt)
			}
		}
	}
}
