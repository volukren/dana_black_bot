package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func TestLanguage(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	if lang, err := st.Language(ctx, 1); err != nil || lang != "" {
		t.Fatalf("unknown chat: %q, %v", lang, err)
	}
	mustSet := func(lang string, manual, want bool) {
		t.Helper()
		changed, err := st.SetLanguage(ctx, 1, lang, manual)
		if err != nil || changed != want {
			t.Fatalf("SetLanguage(%q, %v) = %v, %v; want %v", lang, manual, changed, err, want)
		}
	}
	mustSet("en", false, true)
	mustSet("es", false, true)
	mustSet("ru", true, true)
	mustSet("en", false, false)
	if lang, _ := st.Language(ctx, 1); lang != "ru" {
		t.Errorf("manual choice must win over Telegram language, got %q", lang)
	}
	if tz, _ := st.Timezone(ctx, 1); tz != "" {
		t.Errorf("timezone must stay unset, got %q", tz)
	}
	if err := st.SetTimezone(ctx, 1, "UTC+5"); err != nil {
		t.Fatal(err)
	}
	if lang, _ := st.Language(ctx, 1); lang != "ru" {
		t.Errorf("SetTimezone must keep language, got %q", lang)
	}
}

func TestMigrateLanguage(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `
		CREATE TABLE subscribers (chat_id INTEGER PRIMARY KEY, subscribed_at INTEGER NOT NULL);
		CREATE TABLE chat_settings (chat_id INTEGER PRIMARY KEY, timezone TEXT NOT NULL);
		INSERT INTO subscribers VALUES (1, 1), (2, 2);
		INSERT INTO chat_settings VALUES (2, 'Europe/Moscow'), (3, 'UTC+5');`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}

	st, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	subs, err := st.Subscribers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []Subscriber{{1, "", "ru"}, {2, "Europe/Moscow", "ru"}}
	if len(subs) != len(want) || subs[0] != want[0] || subs[1] != want[1] {
		t.Errorf("got %+v, want %+v", subs, want)
	}
	if lang, _ := st.Language(ctx, 3); lang != "ru" {
		t.Errorf("chat 3: %q", lang)
	}
	if _, err := st.SetLanguage(ctx, 1, "en", false); err != nil {
		t.Fatal(err)
	}
	st.Close()
	st, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if lang, _ := st.Language(ctx, 1); lang != "en" {
		t.Errorf("reopen must not migrate again, got %q", lang)
	}
	if _, err := st.SetLanguage(ctx, 9, "fr", true); err != nil {
		t.Fatal(err)
	}
}
