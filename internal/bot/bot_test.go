package bot

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"dana_black_bot/internal/i18n"
	"dana_black_bot/internal/storage"
	"dana_black_bot/internal/telegram"
)

func TestParseTimezone(t *testing.T) {
	cases := []struct {
		in, name string
		offset   int
	}{
		{"Europe/Moscow", "Europe/Moscow", 3 * 3600},
		{" Asia/Almaty ", "Asia/Almaty", 5 * 3600},
		{"+5", "UTC+5", 5 * 3600},
		{"utc+05", "UTC+5", 5 * 3600},
		{"GMT-3:30", "UTC-3:30", -(3*3600 + 30*60)},
		{"UTC+5:30", "UTC+5:30", 5*3600 + 30*60},
		{"+0", "UTC+0", 0},
		{"UTC", "UTC", 0},
		{"+14", "UTC+14", 14 * 3600},
	}
	at := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	for _, c := range cases {
		loc, name, err := parseTimezone(c.in)
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if name != c.name {
			t.Errorf("%q: name %q, want %q", c.in, name, c.name)
		}
		if _, off := at.In(loc).Zone(); off != c.offset {
			t.Errorf("%q: offset %d, want %d", c.in, off, c.offset)
		}
		if _, again, err := parseTimezone(name); err != nil || again != name {
			t.Errorf("%q: round trip gave %q, %v", name, again, err)
		}
	}

	for _, bad := range []string{"", "Local", "Moscow", "Europe/Nowhere", "+15", "-13", "+5:7", "+5:60", "+abc", "+"} {
		if _, _, err := parseTimezone(bad); err == nil {
			t.Errorf("%q: expected error", bad)
		}
	}
}

func TestPresetsLoad(t *testing.T) {
	for _, l := range i18n.All {
		for _, p := range i18n.Get(l).TzPresets {
			if _, _, err := parseTimezone(p.Name); err != nil {
				t.Errorf("%s: %s (%s): %v", l, p.Label, p.Name, err)
			}
			if len(tzCallbackPrefix+p.Name) > 64 {
				t.Errorf("%s: %s: callback data longer than 64 bytes", l, p.Name)
			}
		}
	}
}

func TestTzLabel(t *testing.T) {
	ru, hi := i18n.Get(i18n.Ru), i18n.Get(i18n.Hi)
	loc, name, _ := parseTimezone("Asia/Almaty")
	if got := tzLabel(name, loc, ru); got != "Казахстан (UTC+5)" {
		t.Errorf("preset: %q", got)
	}
	loc, name, _ = parseTimezone("+5:30")
	if got := tzLabel(name, loc, ru); got != "UTC+5:30" {
		t.Errorf("offset: %q", got)
	}
	loc, name, _ = parseTimezone("Asia/Kolkata")
	if got := tzLabel(name, loc, ru); got != "Asia/Kolkata (UTC+5:30)" {
		t.Errorf("other: %q", got)
	}
	if got := tzLabel(name, loc, hi); got != "भारत (UTC+5:30)" {
		t.Errorf("preset of another language: %q", got)
	}
}

type sentMsg struct {
	chat int64
	html string
}

type fakeSender struct{ msgs []sentMsg }

func (f *fakeSender) SendMessage(_ context.Context, chat int64, html string) error {
	f.msgs = append(f.msgs, sentMsg{chat, html})
	return nil
}

func TestBroadcastUsesSubscriberTimezone(t *testing.T) {
	ctx := context.Background()
	st, err := storage.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	for _, id := range []int64{1, 2, 3} {
		if _, err := st.Subscribe(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SetTimezone(ctx, 1, "Asia/Almaty"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetTimezone(ctx, 1, "Europe/Moscow"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetTimezone(ctx, 2, "UTC+5"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetLanguage(ctx, 1, "en", false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetLanguage(ctx, 4, "es", true); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Subscribe(ctx, 4); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Unsubscribe(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Subscribe(ctx, 2); err != nil {
		t.Fatal(err)
	}

	sender := &fakeSender{}
	b := &Bot{Sender: sender, Store: st, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	at := time.Date(2026, 12, 6, 3, 0, 0, 0, time.UTC)
	renders := 0
	b.Broadcast(ctx, func(loc *time.Location, lang i18n.Lang) string {
		renders++
		if loc == nil {
			return "default " + string(lang)
		}
		return at.In(loc).Format("15:04 MST") + " " + string(lang)
	})

	got := map[int64]string{}
	for _, m := range sender.msgs {
		got[m.chat] = m.html
	}
	want := map[int64]string{1: "06:00 MSK en", 2: "08:00 UTC+5 en", 3: "default en", 4: "default es"}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("chat %d: got %q, want %q", id, got[id], w)
		}
	}
	if renders != 4 {
		t.Errorf("renders = %d, want 4", renders)
	}
}

type fakeStore struct {
	Store
	lang   string
	manual bool
	writes int
}

func (f *fakeStore) Language(context.Context, int64) (string, error) { return f.lang, nil }

func (f *fakeStore) SetLanguage(_ context.Context, _ int64, lang string, manual bool) (bool, error) {
	f.writes++
	if f.manual && !manual {
		return false, nil
	}
	f.lang, f.manual = lang, f.manual || manual
	return true, nil
}

func TestChatLang(t *testing.T) {
	b := &Bot{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	private := telegram.Chat{ID: 1, Type: "private"}
	group := telegram.Chat{ID: 2, Type: "group"}
	user := func(code string) *telegram.User { return &telegram.User{LanguageCode: code} }

	cases := []struct {
		name   string
		store  fakeStore
		chat   telegram.Chat
		from   *telegram.User
		want   i18n.Lang
		stored string
	}{
		{"new user", fakeStore{}, private, user("pt-br"), i18n.Pt, "pt"},
		{"unsupported", fakeStore{}, private, user("it"), i18n.En, "en"},
		{"no language code", fakeStore{lang: "ru"}, private, user(""), i18n.Ru, "ru"},
		{"telegram language changed", fakeStore{lang: "ru"}, private, user("es"), i18n.Es, "es"},
		{"manual wins", fakeStore{lang: "ru", manual: true}, private, user("es"), i18n.Ru, "ru"},
		{"group keeps first", fakeStore{lang: "fr"}, group, user("es"), i18n.Fr, "fr"},
		{"group without language", fakeStore{}, group, user("ar"), i18n.Ar, "ar"},
		{"nothing known", fakeStore{}, private, nil, i18n.En, ""},
	}
	for _, c := range cases {
		st := c.store
		b.Store = &st
		if got := b.chatLang(context.Background(), c.chat, c.from); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
		if st.lang != c.stored {
			t.Errorf("%s: stored %q, want %q", c.name, st.lang, c.stored)
		}
	}

	st := fakeStore{lang: "ru"}
	b.Store = &st
	b.chatLang(context.Background(), private, user("ru"))
	if st.writes != 0 {
		t.Error("unchanged language must not be written")
	}
}
