package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"dana_black_bot/internal/bot"
	"dana_black_bot/internal/espn"
	"dana_black_bot/internal/notify"
	"dana_black_bot/internal/storage"
	"dana_black_bot/internal/telegram"
	"dana_black_bot/internal/tracker"
)

type config struct {
	Token        string
	DBPath       string
	TimeZone     *time.Location
	ReminderLead time.Duration
	LiveInterval time.Duration
	IdleInterval time.Duration
	Debug        bool
}

func loadConfig() (config, error) {
	c := config{
		Token:  os.Getenv("TELEGRAM_BOT_TOKEN"),
		DBPath: envOr("DB_PATH", "bot.db"),
		Debug:  os.Getenv("DEBUG") != "",
	}
	if c.Token == "" {
		return c, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}
	var err error
	if c.TimeZone, err = time.LoadLocation(envOr("TIMEZONE", "UTC")); err != nil {
		return c, fmt.Errorf("TIMEZONE: %w", err)
	}
	durations := []struct {
		env string
		def string
		dst *time.Duration
	}{
		{"REMINDER_LEAD", "1h", &c.ReminderLead},
		{"LIVE_POLL_INTERVAL", "30s", &c.LiveInterval},
		{"IDLE_POLL_INTERVAL", "30m", &c.IdleInterval},
	}
	for _, d := range durations {
		if *d.dst, err = time.ParseDuration(envOr(d.env, d.def)); err != nil {
			return c, fmt.Errorf("%s: %w", d.env, err)
		}
	}
	return c, nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	level := slog.LevelInfo
	if cfg.Debug {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := storage.Open(ctx, cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer store.Close()

	provider := espn.New()
	rules := notify.Rules{ReminderLead: cfg.ReminderLead, Loc: cfg.TimeZone}
	tg := telegram.New(cfg.Token)

	b := &bot.Bot{
		TG:           tg,
		Store:        store,
		Provider:     provider,
		Rules:        rules,
		Log:          log.With("component", "bot"),
		SendInterval: 40 * time.Millisecond,
	}
	t := &tracker.Tracker{
		Provider:      provider,
		Store:         store,
		Broadcaster:   b,
		Rules:         rules,
		Log:           log.With("component", "tracker"),
		LiveInterval:  cfg.LiveInterval,
		IdleInterval:  cfg.IdleInterval,
		ErrorInterval: time.Minute,
		Lookback:      18 * time.Hour,
	}

	log.Info("starting", "db", cfg.DBPath, "tz", cfg.TimeZone, "reminder_lead", cfg.ReminderLead)
	var wg sync.WaitGroup
	wg.Go(func() { b.Run(ctx) })
	wg.Go(func() { t.Run(ctx) })
	wg.Wait()
	log.Info("stopped")
	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
