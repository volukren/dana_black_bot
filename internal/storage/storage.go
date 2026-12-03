package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS subscribers (
	chat_id       INTEGER PRIMARY KEY,
	subscribed_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS chat_settings (
	chat_id     INTEGER PRIMARY KEY,
	timezone    TEXT NOT NULL DEFAULT '',
	lang        TEXT NOT NULL DEFAULT '',
	lang_manual INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS sent_notifications (
	key     TEXT PRIMARY KEY,
	sent_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS seen_events (
	event_id      TEXT PRIMARY KEY,
	first_seen_at INTEGER NOT NULL
);
`

func Open(ctx context.Context, path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if err := addLanguage(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate language: %w", err)
	}
	return &Store{db: db}, nil
}

func addLanguage(ctx context.Context, db *sql.DB) error {
	var n int
	err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM pragma_table_info('chat_settings') WHERE name = 'lang'`).Scan(&n)
	if err != nil || n > 0 {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`ALTER TABLE chat_settings ADD COLUMN lang TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE chat_settings ADD COLUMN lang_manual INTEGER NOT NULL DEFAULT 0`,
		`UPDATE chat_settings SET lang = 'ru'`,
		`INSERT OR IGNORE INTO chat_settings (chat_id, timezone, lang)
			SELECT chat_id, '', 'ru' FROM subscribers`,
	} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Subscribe(ctx context.Context, chatID int64) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO subscribers (chat_id, subscribed_at) VALUES (?, ?)`,
		chatID, time.Now().Unix())
	return affected(res, err)
}

func (s *Store) Unsubscribe(ctx context.Context, chatID int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM subscribers WHERE chat_id = ?`, chatID)
	return affected(res, err)
}

type Subscriber struct {
	ChatID   int64
	Timezone string
	Lang     string
}

func (s *Store) Subscribers(ctx context.Context) ([]Subscriber, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.chat_id, COALESCE(c.timezone, ''), COALESCE(c.lang, '')
		FROM subscribers s LEFT JOIN chat_settings c ON c.chat_id = s.chat_id
		ORDER BY s.subscribed_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var subs []Subscriber
	for rows.Next() {
		var sub Subscriber
		if err := rows.Scan(&sub.ChatID, &sub.Timezone, &sub.Lang); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, rows.Err()
}

func (s *Store) SetTimezone(ctx context.Context, chatID int64, tz string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO chat_settings (chat_id, timezone) VALUES (?, ?)
		ON CONFLICT (chat_id) DO UPDATE SET timezone = excluded.timezone`,
		chatID, tz)
	return err
}

func (s *Store) Timezone(ctx context.Context, chatID int64) (string, error) {
	var tz string
	err := s.db.QueryRowContext(ctx, `SELECT timezone FROM chat_settings WHERE chat_id = ?`, chatID).Scan(&tz)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return tz, err
}

func (s *Store) SetLanguage(ctx context.Context, chatID int64, lang string, manual bool) (bool, error) {
	q := `
		INSERT INTO chat_settings (chat_id, timezone, lang, lang_manual) VALUES (?, '', ?, 1)
		ON CONFLICT (chat_id) DO UPDATE SET lang = excluded.lang, lang_manual = 1`
	if !manual {
		q = `
		INSERT INTO chat_settings (chat_id, timezone, lang) VALUES (?, '', ?)
		ON CONFLICT (chat_id) DO UPDATE SET lang = excluded.lang WHERE lang_manual = 0`
	}
	res, err := s.db.ExecContext(ctx, q, chatID, lang)
	return affected(res, err)
}

func (s *Store) Language(ctx context.Context, chatID int64) (string, error) {
	var lang string
	err := s.db.QueryRowContext(ctx, `SELECT lang FROM chat_settings WHERE chat_id = ?`, chatID).Scan(&lang)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return lang, err
}

func (s *Store) MarkSent(ctx context.Context, key string) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO sent_notifications (key, sent_at) VALUES (?, ?)`,
		key, time.Now().Unix())
	return affected(res, err)
}

func (s *Store) WasSent(ctx context.Context, key string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM sent_notifications WHERE key = ?`, key).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) MarkEventSeen(ctx context.Context, eventID string) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO seen_events (event_id, first_seen_at) VALUES (?, ?)`,
		eventID, time.Now().Unix())
	return affected(res, err)
}

func affected(res sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
