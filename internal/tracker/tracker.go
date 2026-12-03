package tracker

import (
	"context"
	"log/slog"
	"time"

	"dana_black_bot/internal/i18n"
	"dana_black_bot/internal/notify"
	"dana_black_bot/internal/ufc"
)

type Store interface {
	MarkSent(ctx context.Context, key string) (bool, error)
	WasSent(ctx context.Context, key string) (bool, error)
	MarkEventSeen(ctx context.Context, eventID string) (bool, error)
}

type Broadcaster interface {
	Broadcast(ctx context.Context, render func(loc *time.Location, lang i18n.Lang) string)
}

type Tracker struct {
	Provider      ufc.Provider
	Store         Store
	Broadcaster   Broadcaster
	Rules         notify.Rules
	Log           *slog.Logger
	LiveInterval  time.Duration
	IdleInterval  time.Duration
	ErrorInterval time.Duration
	Lookback      time.Duration
	Now           func() time.Time
}

func (t *Tracker) Run(ctx context.Context) {
	for {
		d := t.Tick(ctx)
		t.Log.Debug("tracker sleeping", "for", d)
		select {
		case <-ctx.Done():
			return
		case <-time.After(d):
		}
	}
}

func (t *Tracker) Tick(ctx context.Context) time.Duration {
	now := t.now()
	events, err := t.Provider.Schedule(ctx, now.Add(-t.Lookback), now.Add(30*24*time.Hour))
	if err != nil {
		t.Log.Error("fetch schedule", "err", err)
		return t.ErrorInterval
	}

	next := t.IdleInterval
	for _, s := range events {
		windowStart := s.Start.Add(-t.Rules.ReminderLead)
		switch {
		case s.State == ufc.StatePre && now.Before(windowStart):
			next = min(next, max(windowStart.Sub(now), time.Second))
			continue
		case s.State == ufc.StatePost && now.After(s.Start.Add(t.Lookback)):
			continue
		}
		if done, err := t.Store.WasSent(ctx, notify.FinishedKey(s.ID)); err != nil {
			t.Log.Error("check finished", "event", s.ID, "err", err)
		} else if done {
			continue
		}

		ev, err := t.Provider.Event(ctx, s.ID)
		if err != nil {
			t.Log.Error("fetch event", "event", s.ID, "err", err)
			next = min(next, t.ErrorInterval)
			continue
		}
		if err := t.process(ctx, ev, now); err != nil {
			t.Log.Error("process event", "event", s.ID, "err", err)
			next = min(next, t.ErrorInterval)
			continue
		}
		if !ev.Finished() {
			next = min(next, t.LiveInterval)
		}
	}
	return next
}

func (t *Tracker) process(ctx context.Context, ev ufc.Event, now time.Time) error {
	firstSeen, err := t.Store.MarkEventSeen(ctx, ev.ID)
	if err != nil {
		return err
	}
	for _, n := range t.Rules.Evaluate(ev, now) {
		isNew, err := t.Store.MarkSent(ctx, n.Key)
		if err != nil {
			return err
		}
		if !isNew {
			continue
		}

		if firstSeen && n.Kind != notify.KindReminder {
			t.Log.Info("skipping past notification", "key", n.Key)
			continue
		}
		t.Log.Info("notify", "key", n.Key)
		t.Broadcaster.Broadcast(ctx, n.Text)
	}
	return nil
}

func (t *Tracker) now() time.Time {
	if t.Now != nil {
		return t.Now()
	}
	return time.Now()
}
