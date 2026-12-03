package espn

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"dana_black_bot/internal/ufc"
)

func newTestClient(t *testing.T) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var file string
		switch {
		case r.URL.Path == "/scoreboard":
			if r.URL.Query().Get("dates") == "" {
				t.Errorf("dates query param missing")
			}
			file = "scoreboard.json"
		case r.URL.Path == "/fightcenter/600061665":
			file = "fightcenter_final.json"
		case r.URL.Path == "/fightcenter/600062700":
			file = "fightcenter_upcoming.json"
		default:
			http.NotFound(w, r)
			return
		}
		data, err := os.ReadFile("testdata/" + file)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	c := New()
	c.ScoreboardURL = srv.URL + "/scoreboard"
	c.FightcenterURL = srv.URL + "/fightcenter/"
	return c
}

func TestSchedule(t *testing.T) {
	c := newTestClient(t)
	events, err := c.Schedule(context.Background(), time.Now(), time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 {
		t.Fatal("no events")
	}
	e := events[0]
	if e.ID != "600062700" || !strings.Contains(e.Name, "Adesanya") {
		t.Errorf("unexpected event %+v", e)
	}
	if want := time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC); !e.Start.Equal(want) {
		t.Errorf("start = %v, want %v", e.Start, want)
	}
	if e.State != ufc.StatePre {
		t.Errorf("state = %q", e.State)
	}
}

func TestEventUpcoming(t *testing.T) {
	ev, err := newTestClient(t).Event(context.Background(), "600062700")
	if err != nil {
		t.Fatal(err)
	}
	if len(ev.Segments) != 2 {
		t.Fatalf("segments = %d, want 2", len(ev.Segments))
	}
	pre, main := ev.Segments[0], ev.Segments[1]
	if pre.Key != ufc.SegmentPrelims || main.Key != ufc.SegmentMain {
		t.Fatalf("segment order = %s, %s", pre.Key, main.Key)
	}
	if len(pre.Fights) != 8 || len(main.Fights) != 6 {
		t.Errorf("fights = %d/%d, want 8/6", len(pre.Fights), len(main.Fights))
	}
	if !pre.Start.Equal(time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC)) ||
		!main.Start.Equal(time.Date(2026, 12, 5, 18, 0, 0, 0, time.UTC)) {
		t.Errorf("segment starts = %v, %v", pre.Start, main.Start)
	}
	mf, ok := main.MainFight()
	if !ok || mf.Order != 1 {
		t.Fatalf("main fight not found")
	}
	names := mf.Red.Name + " " + mf.Blue.Name
	if !strings.Contains(names, "Adesanya") || !strings.Contains(names, "Magomedov") {
		t.Errorf("main event = %s", names)
	}
	if ev.Finished() || pre.Started() {
		t.Error("upcoming event must not be started/finished")
	}
}

func TestEventFinal(t *testing.T) {
	ev, err := newTestClient(t).Event(context.Background(), "600061665")
	if err != nil {
		t.Fatal(err)
	}
	if !ev.Finished() {
		t.Fatal("event should be finished")
	}
	main, _ := ev.Segment(ufc.SegmentMain)
	mf, _ := main.MainFight()
	if mf.Winner == 0 {
		t.Fatal("main event winner missing")
	}
	winner := mf.Red
	if mf.Winner == 2 {
		winner = mf.Blue
	}
	if winner.Name != "Navajo Stirling" {
		t.Errorf("winner = %q", winner.Name)
	}
	if mf.Method != "KO/TKO" || mf.MethodDetail != "Punch" || mf.Round != 2 || mf.Clock != "4:58" {
		t.Errorf("result = %q %q r%d %s", mf.Method, mf.MethodDetail, mf.Round, mf.Clock)
	}
}

func TestParseTime(t *testing.T) {
	for _, s := range []string{"2026-12-05T15:00Z", "2026-12-05T15:00:00.000+00:00", "2026-12-05T18:00:00+03:00"} {
		got, err := parseTime(s)
		if err != nil {
			t.Errorf("%s: %v", s, err)
			continue
		}
		if !got.Equal(time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC)) {
			t.Errorf("%s -> %v", s, got)
		}
	}
}
