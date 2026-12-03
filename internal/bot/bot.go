package bot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"dana_black_bot/internal/i18n"
	"dana_black_bot/internal/notify"
	"dana_black_bot/internal/storage"
	"dana_black_bot/internal/telegram"
	"dana_black_bot/internal/ufc"
)

type Store interface {
	Subscribe(ctx context.Context, chatID int64) (bool, error)
	Unsubscribe(ctx context.Context, chatID int64) (bool, error)
	Subscribers(ctx context.Context) ([]storage.Subscriber, error)
	SetTimezone(ctx context.Context, chatID int64, tz string) error
	Timezone(ctx context.Context, chatID int64) (string, error)
	SetLanguage(ctx context.Context, chatID int64, lang string, manual bool) (bool, error)
	Language(ctx context.Context, chatID int64) (string, error)
}

type Sender interface {
	SendMessage(ctx context.Context, chatID int64, html string) error
}

type Bot struct {
	TG           *telegram.Client
	Sender       Sender
	Store        Store
	Provider     ufc.Provider
	Rules        notify.Rules
	Log          *slog.Logger
	SendInterval time.Duration

	locMu sync.Mutex
	locs  map[string]*time.Location
}

func commands(lang i18n.Lang) []telegram.BotCommand {
	c := i18n.Get(lang).Commands
	return []telegram.BotCommand{
		{Command: "start", Description: c.Start},
		{Command: "next", Description: c.Next},
		{Command: "tz", Description: c.Tz},
		{Command: "lang", Description: c.Lang},
		{Command: "stop", Description: c.Stop},
		{Command: "help", Description: c.Help},
	}
}

func (b *Bot) setCommands(ctx context.Context) {
	for _, l := range i18n.All {
		if err := b.TG.SetMyCommands(ctx, commands(l), string(l), 0); err != nil {
			b.Log.Warn("set commands", "lang", l, "err", err)
		}
	}
	if err := b.TG.SetMyCommands(ctx, commands(i18n.Default), "", 0); err != nil {
		b.Log.Warn("set commands", "err", err)
	}
}

func (b *Bot) Run(ctx context.Context) {
	b.setCommands(ctx)
	var offset int64
	for ctx.Err() == nil {
		ups, err := b.TG.GetUpdates(ctx, offset, 50*time.Second)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			b.Log.Error("get updates", "err", err)
			sleep(ctx, 3*time.Second)
			continue
		}
		for _, u := range ups {
			offset = u.UpdateID + 1
			switch {
			case u.Message != nil:
				b.handle(ctx, u.Message)
			case u.CallbackQuery != nil:
				b.handleCallback(ctx, u.CallbackQuery)
			}
		}
	}
}

func (b *Bot) handle(ctx context.Context, m *telegram.Message) {
	cmd, arg, _ := strings.Cut(strings.TrimSpace(m.Text), " ")
	cmd, _, _ = strings.Cut(cmd, "@")
	arg = strings.TrimSpace(arg)
	chat := m.Chat.ID
	if !strings.HasPrefix(cmd, "/") {
		return
	}
	lang := b.chatLang(ctx, m.Chat, m.From)
	t := i18n.Get(lang)

	switch cmd {
	case "/start":
		isNew, err := b.Store.Subscribe(ctx, chat)
		if err != nil {
			b.Log.Error("subscribe", "chat", chat, "err", err)
			b.reply(ctx, chat, t.SubscribeFailed)
			return
		}
		if isNew {
			b.Log.Info("subscribed", "chat", chat, "lang", lang)
			b.reply(ctx, chat, t.Subscribed+"\n\n"+t.Help)
			if tz, err := b.Store.Timezone(ctx, chat); err == nil && tz == "" {
				b.askTimezone(ctx, chat, t)
			}
		} else {
			b.reply(ctx, chat, t.AlreadySubscribed)
		}
	case "/stop":
		if _, err := b.Store.Unsubscribe(ctx, chat); err != nil {
			b.Log.Error("unsubscribe", "chat", chat, "err", err)
			b.reply(ctx, chat, t.UnsubscribeFailed)
			return
		}
		b.Log.Info("unsubscribed", "chat", chat)
		b.reply(ctx, chat, t.Unsubscribed)
	case "/next":
		b.reply(ctx, chat, b.nextEventText(ctx, b.chatLoc(ctx, chat), lang))
	case "/tz":
		if arg == "" {
			b.askTimezone(ctx, chat, t)
			return
		}
		if label, ok := b.setTimezone(ctx, chat, arg, t); ok {
			b.reply(ctx, chat, fmt.Sprintf(t.TzSet, escape(label)))
		} else {
			b.reply(ctx, chat, t.TzUnknown)
		}
	case "/lang":
		l, ok := i18n.Parse(arg)
		if !ok {
			b.askLanguage(ctx, chat, lang)
			return
		}
		if !b.setLanguage(ctx, chat, l) {
			b.reply(ctx, chat, t.SaveFailed)
			return
		}
		nt := i18n.Get(l)
		b.reply(ctx, chat, fmt.Sprintf(nt.LangSet, escape(nt.Name)))
	case "/help":
		b.reply(ctx, chat, t.Help)
	}
}

func (b *Bot) handleCallback(ctx context.Context, q *telegram.CallbackQuery) {
	if q.Message == nil {
		b.answer(ctx, q.ID, "")
		return
	}
	chat := q.Message.Chat.ID
	t := i18n.Get(b.chatLang(ctx, q.Message.Chat, &q.From))

	var text string
	if name, ok := strings.CutPrefix(q.Data, tzCallbackPrefix); ok {
		label, ok := b.setTimezone(ctx, chat, name, t)
		if !ok {
			b.answer(ctx, q.ID, t.SaveFailed)
			return
		}
		text = fmt.Sprintf(t.TzSaved, escape(label))
	} else if code, ok := strings.CutPrefix(q.Data, langCallbackPrefix); ok {
		l, ok := i18n.Parse(code)
		if !ok || !b.setLanguage(ctx, chat, l) {
			b.answer(ctx, q.ID, t.SaveFailed)
			return
		}
		t = i18n.Get(l)
		text = fmt.Sprintf(t.LangSet, escape(t.Name))
	} else {
		b.answer(ctx, q.ID, "")
		return
	}
	b.answer(ctx, q.ID, t.Saved)
	if err := b.TG.EditMessage(ctx, chat, q.Message.MessageID, text); err != nil {
		b.Log.Error("edit message", "chat", chat, "err", err)
	}
}

const langCallbackPrefix = "lang:"

func (b *Bot) chatLang(ctx context.Context, chat telegram.Chat, from *telegram.User) i18n.Lang {
	stored, err := b.Store.Language(ctx, chat.ID)
	if err != nil {
		b.Log.Error("get language", "chat", chat.ID, "err", err)
	}
	current, known := i18n.Parse(stored)
	if from == nil || from.LanguageCode == "" || (known && chat.Type != "private") {
		if known {
			return current
		}
		return i18n.Default
	}
	detected, ok := i18n.Parse(from.LanguageCode)
	if !ok {
		detected = i18n.Default
	}
	if known && detected == current {
		return current
	}
	changed, err := b.Store.SetLanguage(ctx, chat.ID, string(detected), false)
	switch {
	case err != nil:
		b.Log.Error("set language", "chat", chat.ID, "err", err)
	case !changed && known:
		return current
	}
	return detected
}

func (b *Bot) setLanguage(ctx context.Context, chat int64, l i18n.Lang) bool {
	if _, err := b.Store.SetLanguage(ctx, chat, string(l), true); err != nil {
		b.Log.Error("set language", "chat", chat, "err", err)
		return false
	}
	b.Log.Info("language set", "chat", chat, "lang", l)
	if err := b.TG.SetMyCommands(ctx, commands(l), "", chat); err != nil {
		b.Log.Warn("set chat commands", "chat", chat, "err", err)
	}
	return true
}

func (b *Bot) askLanguage(ctx context.Context, chat int64, current i18n.Lang) {
	const perRow = 2
	var rows [][]telegram.InlineKeyboardButton
	for i, l := range i18n.All {
		if i%perRow == 0 {
			rows = append(rows, nil)
		}
		label := i18n.Get(l).Name
		if l == current {
			label = "✓ " + label
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], telegram.InlineKeyboardButton{
			Text:         label,
			CallbackData: langCallbackPrefix + string(l),
		})
	}
	kb := &telegram.InlineKeyboardMarkup{InlineKeyboard: rows}
	if err := b.TG.SendKeyboard(ctx, chat, i18n.Get(current).LangPrompt, kb); err != nil {
		b.Log.Error("ask language", "chat", chat, "err", err)
	}
}

func (b *Bot) answer(ctx context.Context, callbackID, text string) {
	if err := b.TG.AnswerCallback(ctx, callbackID, text); err != nil {
		b.Log.Error("answer callback", "err", err)
	}
}

func (b *Bot) askTimezone(ctx context.Context, chat int64, t *i18n.Messages) {
	text := t.TzPrompt
	if name, err := b.Store.Timezone(ctx, chat); err == nil && name != "" {
		if loc, _, err := parseTimezone(name); err == nil {
			text = fmt.Sprintf(t.TzCurrent, escape(tzLabel(name, loc, t))) + "\n\n" + text
		}
	}
	if err := b.TG.SendKeyboard(ctx, chat, text, tzKeyboard(t)); err != nil {
		b.Log.Error("ask timezone", "chat", chat, "err", err)
	}
}

func (b *Bot) setTimezone(ctx context.Context, chat int64, input string, t *i18n.Messages) (string, bool) {
	loc, name, err := parseTimezone(input)
	if err != nil {
		return "", false
	}
	if err := b.Store.SetTimezone(ctx, chat, name); err != nil {
		b.Log.Error("set timezone", "chat", chat, "err", err)
		return "", false
	}
	b.Log.Info("timezone set", "chat", chat, "tz", name)
	return tzLabel(name, loc, t), true
}

func (b *Bot) chatLoc(ctx context.Context, chat int64) *time.Location {
	name, err := b.Store.Timezone(ctx, chat)
	if err != nil {
		b.Log.Error("get timezone", "chat", chat, "err", err)
	}
	return b.loc(name)
}

func (b *Bot) loc(name string) *time.Location {
	if name == "" {
		return nil
	}
	b.locMu.Lock()
	defer b.locMu.Unlock()
	if l, ok := b.locs[name]; ok {
		return l
	}
	l, _, err := parseTimezone(name)
	if err != nil {
		b.Log.Warn("bad stored timezone", "tz", name, "err", err)
	}
	if b.locs == nil {
		b.locs = map[string]*time.Location{}
	}
	b.locs[name] = l
	return l
}

func (b *Bot) nextEventText(ctx context.Context, loc *time.Location, lang i18n.Lang) string {
	t := i18n.Get(lang)
	now := time.Now()
	events, err := b.Provider.Schedule(ctx, now.Add(-24*time.Hour), now.Add(90*24*time.Hour))
	if err != nil {
		b.Log.Error("next: schedule", "err", err)
		return t.ScheduleFailed
	}
	for _, s := range events {
		if s.State == ufc.StatePost {
			continue
		}
		ev, err := b.Provider.Event(ctx, s.ID)
		if err != nil {
			b.Log.Error("next: event", "event", s.ID, "err", err)
			return t.CardFailed
		}
		prefix := "📅 <b>" + escape(ev.Name) + "</b>"
		if s.State == ufc.StateIn {
			prefix += t.LiveNow
		}
		return prefix + "\n\n" + b.Rules.CardText(ev, loc, lang)
	}
	return t.NoEvents
}

func (b *Bot) Broadcast(ctx context.Context, render func(loc *time.Location, lang i18n.Lang) string) {
	subs, err := b.Store.Subscribers(ctx)
	if err != nil {
		b.Log.Error("broadcast: list subscribers", "err", err)
		return
	}
	sent := 0
	type variant struct{ tz, lang string }
	texts := map[variant]string{}
	for i, sub := range subs {
		id := sub.ChatID
		lang, ok := i18n.Parse(sub.Lang)
		if !ok {
			lang = i18n.Default
		}
		v := variant{sub.Timezone, string(lang)}
		html, ok := texts[v]
		if !ok {
			html = render(b.loc(sub.Timezone), lang)
			texts[v] = html
		}
		if i > 0 {
			sleep(ctx, b.SendInterval)
		}
		if ctx.Err() != nil {
			return
		}
		err := b.sender().SendMessage(ctx, id, html)
		switch {
		case err == nil:
			sent++
		case errors.Is(err, telegram.ErrForbidden):
			b.Log.Info("chat blocked the bot, unsubscribing", "chat", id)
			if _, err := b.Store.Unsubscribe(ctx, id); err != nil {
				b.Log.Error("unsubscribe blocked chat", "chat", id, "err", err)
			}
		default:
			b.Log.Error("broadcast send", "chat", id, "err", err)
		}
	}
	b.Log.Info("broadcast done", "sent", sent, "subscribers", len(subs))
}

func (b *Bot) reply(ctx context.Context, chat int64, html string) {
	if err := b.sender().SendMessage(ctx, chat, html); err != nil {
		b.Log.Error("reply", "chat", chat, "err", err)
	}
}

func (b *Bot) sender() Sender {
	if b.Sender != nil {
		return b.Sender
	}
	return b.TG
}

func sleep(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func escape(s string) string { return htmlEscaper.Replace(s) }
