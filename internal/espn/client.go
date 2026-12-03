package espn

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"dana_black_bot/internal/ufc"
)

const (
	defaultScoreboardURL  = "https://site.api.espn.com/apis/site/v2/sports/mma/ufc/scoreboard"
	defaultFightcenterURL = "https://site.web.api.espn.com/apis/common/v3/sports/mma/ufc/fightcenter/"
)

type Client struct {
	HTTP           *http.Client
	ScoreboardURL  string
	FightcenterURL string
}

func New() *Client {
	return &Client{
		HTTP:           &http.Client{Timeout: 20 * time.Second},
		ScoreboardURL:  defaultScoreboardURL,
		FightcenterURL: defaultFightcenterURL,
	}
}

var _ ufc.Provider = (*Client)(nil)

func (c *Client) Schedule(ctx context.Context, from, to time.Time) ([]ufc.EventSummary, error) {
	q := url.Values{}
	q.Set("dates", from.UTC().Format("20060102")+"-"+to.UTC().Format("20060102"))
	var sb scoreboard
	if err := c.get(ctx, c.ScoreboardURL+"?"+q.Encode(), &sb); err != nil {
		return nil, fmt.Errorf("espn scoreboard: %w", err)
	}
	return parseScoreboard(sb)
}

func (c *Client) Event(ctx context.Context, id string) (ufc.Event, error) {
	q := url.Values{}
	q.Set("region", "us")
	q.Set("lang", "en")
	var fc fightcenter
	if err := c.get(ctx, c.FightcenterURL+url.PathEscape(id)+"?"+q.Encode(), &fc); err != nil {
		return ufc.Event{}, fmt.Errorf("espn fightcenter %s: %w", id, err)
	}
	return parseFightcenter(fc)
}

func (c *Client) get(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type scoreboard struct {
	Events []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Date   string `json:"date"`
		Status status `json:"status"`
	} `json:"events"`
}

type fightcenter struct {
	Event struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Date string `json:"date"`
	} `json:"event"`
	Cards map[string]struct {
		Name         string        `json:"name"`
		DisplayName  string        `json:"displayName"`
		Competitions []competition `json:"competitions"`
	} `json:"cards"`
}

type competition struct {
	ID          string `json:"id"`
	Date        string `json:"date"`
	MatchNumber int    `json:"matchNumber"`
	Note        string `json:"note"`
	Type        struct {
		Text string `json:"text"`
	} `json:"type"`
	Status      status `json:"status"`
	Competitors []struct {
		Order         int    `json:"order"`
		Winner        bool   `json:"winner"`
		DisplayRecord string `json:"displayRecord"`
		Athlete       struct {
			DisplayName string `json:"displayName"`
		} `json:"athlete"`
	} `json:"competitors"`
}

type status struct {
	DisplayClock string `json:"displayClock"`
	Period       int    `json:"period"`
	Type         struct {
		Name      string `json:"name"`
		State     string `json:"state"`
		Completed bool   `json:"completed"`
	} `json:"type"`
	Result *struct {
		ShortDisplayName   string `json:"shortDisplayName"`
		DisplayName        string `json:"displayName"`
		DisplayDescription string `json:"displayDescription"`
	} `json:"result"`
}

func parseScoreboard(sb scoreboard) ([]ufc.EventSummary, error) {
	out := make([]ufc.EventSummary, 0, len(sb.Events))
	for _, e := range sb.Events {
		start, err := parseTime(e.Date)
		if err != nil {
			return nil, fmt.Errorf("event %s: %w", e.ID, err)
		}
		out = append(out, ufc.EventSummary{ID: e.ID, Name: e.Name, Start: start, State: parseState(e.Status.Type.State)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out, nil
}

func parseFightcenter(fc fightcenter) (ufc.Event, error) {
	ev := ufc.Event{ID: fc.Event.ID, Name: fc.Event.Name}
	start, err := parseTime(fc.Event.Date)
	if err != nil {
		return ev, fmt.Errorf("event date: %w", err)
	}
	ev.Start = start

	for key, card := range fc.Cards {
		seg := ufc.Segment{Key: segmentKey(key), Name: card.DisplayName}
		for _, c := range card.Competitions {
			f, err := parseFight(c)
			if err != nil {
				return ev, err
			}
			fStart, _ := parseTime(c.Date)
			if !fStart.IsZero() && (seg.Start.IsZero() || fStart.Before(seg.Start)) {
				seg.Start = fStart
			}
			seg.Fights = append(seg.Fights, f)
		}
		if len(seg.Fights) == 0 {
			continue
		}
		sort.Slice(seg.Fights, func(i, j int) bool { return seg.Fights[i].Order < seg.Fights[j].Order })
		ev.Segments = append(ev.Segments, seg)
	}
	sort.Slice(ev.Segments, func(i, j int) bool {
		a, b := ev.Segments[i], ev.Segments[j]
		if !a.Start.Equal(b.Start) {
			return a.Start.Before(b.Start)
		}
		return segmentRank(a.Key) < segmentRank(b.Key)
	})
	return ev, nil
}

func parseFight(c competition) (ufc.Fight, error) {
	f := ufc.Fight{
		ID:          c.ID,
		Order:       c.MatchNumber,
		WeightClass: c.Type.Text,
		Note:        c.Note,
		State:       parseState(c.Status.Type.State),
		Round:       c.Status.Period,
		Clock:       c.Status.DisplayClock,
	}
	if r := c.Status.Result; r != nil {
		f.Method = r.ShortDisplayName
		if f.Method == "" {
			f.Method = r.DisplayName
		}
		f.MethodDetail = r.DisplayDescription
	}

	for _, comp := range c.Competitors {
		fighter := ufc.Fighter{Name: comp.Athlete.DisplayName, Record: comp.DisplayRecord}
		corner := 1
		if comp.Order == 2 {
			corner = 2
		}
		if corner == 1 {
			f.Red = fighter
		} else {
			f.Blue = fighter
		}
		if comp.Winner {
			f.Winner = corner
		}
	}
	if f.Red.Name == "" || f.Blue.Name == "" {
		return f, fmt.Errorf("fight %s: expected two competitors, got %d", c.ID, len(c.Competitors))
	}
	return f, nil
}

func segmentKey(espnKey string) string {
	switch espnKey {
	case "main":
		return ufc.SegmentMain
	case "prelims1":
		return ufc.SegmentPrelims
	case "prelims2":
		return ufc.SegmentEarlyPrelims
	default:
		return espnKey
	}
}

func segmentRank(key string) int {
	switch key {
	case ufc.SegmentEarlyPrelims:
		return 0
	case ufc.SegmentPrelims:
		return 1
	case ufc.SegmentMain:
		return 2
	default:
		return 3
	}
}

func parseState(s string) ufc.State {
	switch s {
	case "in":
		return ufc.StateIn
	case "post":
		return ufc.StatePost
	default:
		return ufc.StatePre
	}
}

var timeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04Z07:00",
	"2006-01-02T15:04:05Z0700",
}

func parseTime(s string) (time.Time, error) {
	for _, l := range timeLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized time %q", s)
}
