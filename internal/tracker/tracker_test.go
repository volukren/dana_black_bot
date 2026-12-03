package tracker

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dana_black_bot/internal/i18n"
	"dana_black_bot/internal/notify"
	"dana_black_bot/internal/storage"
	"dana_black_bot/internal/ufc"
)

var start = time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC)

type fakeProvider struct {
	ev         ufc.Event
	eventCalls int
}

func (p *fakeProvider) Schedule(context.Context, time.Time, time.Time) ([]ufc.EventSummary, error) {
	state := ufc.StatePre
	for _, s := range p.ev.Segments {
		if s.Started() {
			state = ufc.StateIn
		}
	}
	if p.ev.Finished() {
		state = ufc.StatePost
	}
	return []ufc.EventSummary{{ID: p.ev.ID, Name: p.ev.Name, Start: p.ev.Start, State: state}}, nil
}

func (p *fakeProvider) Event(context.Context, string) (ufc.Event, error) {
	p.eventCalls++
	return p.ev, nil
}

type recorder struct{ msgs []string }

func (r *recorder) Broadcast(_ context.Context, render func(*time.Location, i18n.Lang) string) {
	r.msgs = append(r.msgs, render(nil, i18n.Ru))
}

func newTracker(t *testing.T, p *fakeProvider, now *time.Time) (*Tracker, *recorder) {
	t.Helper()
	st, err := storage.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	rec := &recorder{}
	return &Tracker{
		Provider:      p,
		Store:         st,
		Broadcaster:   rec,
		Rules:         notify.Rules{ReminderLead: time.Hour, Loc: time.UTC},
		Log:           slog.New(slog.NewTextHandler(io.Discard, nil)),
		LiveInterval:  30 * time.Second,
		IdleInterval:  30 * time.Minute,
		ErrorInterval: time.Minute,
		Lookback:      18 * time.Hour,
		Now:           func() time.Time { return *now },
	}, rec
}

func event() ufc.Event {
	return ufc.Event{ID: "e1", Name: "UFC 999", Start: start, Segments: []ufc.Segment{
		{Key: ufc.SegmentMain, Name: "Main Card", Start: start, Fights: []ufc.Fight{
			{ID: "m1", Order: 1, Red: ufc.Fighter{Name: "A"}, Blue: ufc.Fighter{Name: "B"}},
			{ID: "m2", Order: 2, Red: ufc.Fighter{Name: "C"}, Blue: ufc.Fighter{Name: "D"}},
		}},
	}}
}

func TestFullEventFlow(t *testing.T) {
	ctx := context.Background()
	p := &fakeProvider{ev: event()}
	now := start.Add(-3 * time.Hour)
	tr, rec := newTracker(t, p, &now)

	if d := tr.Tick(ctx); d != 30*time.Minute {
		t.Fatalf("idle delay = %v, want 30m (capped by IdleInterval)", d)
	}
	now = start.Add(-80 * time.Minute)
	if d := tr.Tick(ctx); d != 20*time.Minute {
		t.Fatalf("delay = %v, want 20m (wake up exactly when the reminder window opens)", d)
	}
	if p.eventCalls != 0 || len(rec.msgs) != 0 {
		t.Fatal("nothing should happen before the reminder window")
	}

	now = start.Add(-time.Hour)
	if d := tr.Tick(ctx); d != 30*time.Second {
		t.Fatalf("live delay = %v", d)
	}
	tr.Tick(ctx)
	if len(rec.msgs) != 1 || !strings.Contains(rec.msgs[0], "Через час") {
		t.Fatalf("expected one reminder, got %q", rec.msgs)
	}

	now = start.Add(time.Minute)
	p.ev.Segments[0].Fights[1].State = ufc.StateIn
	tr.Tick(ctx)
	p.ev.Segments[0].Fights[1] = withResult(p.ev.Segments[0].Fights[1], 1, "KO/TKO")
	p.ev.Segments[0].Fights[0].State = ufc.StateIn
	tr.Tick(ctx)
	tr.Tick(ctx)
	p.ev.Segments[0].Fights[0] = withResult(p.ev.Segments[0].Fights[0], 2, "U Dec")
	if d := tr.Tick(ctx); d != 30*time.Minute {
		t.Errorf("after the event the tracker should go idle, got %v", d)
	}
	calls := p.eventCalls
	tr.Tick(ctx)
	if p.eventCalls != calls {
		t.Error("finished event must not be fetched again")
	}

	want := []string{"Через час", "Начался основной кард", "<b>C</b> победил(а) D", "главный бой", "<b>B</b> победил(а) A", "завершён"}
	if len(rec.msgs) != len(want) {
		t.Fatalf("got %d messages, want %d:\n%s", len(rec.msgs), len(want), strings.Join(rec.msgs, "\n---\n"))
	}
	for i, w := range want {
		if !strings.Contains(rec.msgs[i], w) {
			t.Errorf("message %d should contain %q:\n%s", i, w, rec.msgs[i])
		}
	}
}

func TestStartMidEventDoesNotFlood(t *testing.T) {
	ctx := context.Background()
	p := &fakeProvider{ev: event()}
	p.ev.Segments[0].Fights[1] = withResult(p.ev.Segments[0].Fights[1], 1, "Sub")
	p.ev.Segments[0].Fights[0].State = ufc.StateIn
	now := start.Add(time.Hour)
	tr, rec := newTracker(t, p, &now)

	tr.Tick(ctx)
	if len(rec.msgs) != 0 {
		t.Fatalf("past events must be skipped on first sight, got %q", rec.msgs)
	}
	p.ev.Segments[0].Fights[0] = withResult(p.ev.Segments[0].Fights[0], 1, "S Dec")
	tr.Tick(ctx)
	if len(rec.msgs) != 2 || !strings.Contains(rec.msgs[0], "<b>A</b> победил(а) B") {
		t.Fatalf("expected new result + finished, got %q", rec.msgs)
	}
}

func withResult(f ufc.Fight, winner int, method string) ufc.Fight {
	f.State, f.Winner, f.Method, f.Round, f.Clock = ufc.StatePost, winner, method, 1, "2:00"
	return f
}
