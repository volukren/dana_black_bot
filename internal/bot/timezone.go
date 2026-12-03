package bot

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dana_black_bot/internal/i18n"
	"dana_black_bot/internal/telegram"
)

const tzCallbackPrefix = "tz:"

var errBadTimezone = errors.New("unknown timezone")

func parseTimezone(s string) (*time.Location, string, error) {
	s = strings.TrimSpace(s)
	upper := strings.ToUpper(s)
	if upper == "UTC" || upper == "GMT" || upper == "Z" {
		return time.UTC, "UTC", nil
	}
	off := upper
	for _, p := range []string{"UTC", "GMT"} {
		off = strings.TrimPrefix(off, p)
	}
	if off != "" && (off[0] == '+' || off[0] == '-') {
		return parseOffset(off)
	}
	if s == "" || s == "Local" || !strings.Contains(s, "/") {
		return nil, "", errBadTimezone
	}
	loc, err := time.LoadLocation(s)
	if err != nil {
		return nil, "", errBadTimezone
	}
	return loc, loc.String(), nil
}

func parseOffset(s string) (*time.Location, string, error) {
	sign := 1
	if s[0] == '-' {
		sign = -1
	}
	hs, ms, hasMin := strings.Cut(s[1:], ":")
	h, err := strconv.Atoi(hs)
	if err != nil || h > 14 || len(hs) > 2 {
		return nil, "", errBadTimezone
	}
	m := 0
	if hasMin {
		if m, err = strconv.Atoi(ms); err != nil || m < 0 || m >= 60 || len(ms) != 2 {
			return nil, "", errBadTimezone
		}
	}
	secs := sign * (h*3600 + m*60)
	if secs < -12*3600 || secs > 14*3600 {
		return nil, "", errBadTimezone
	}
	name := "UTC" + formatOffset(secs)
	return time.FixedZone(name, secs), name, nil
}

func formatOffset(secs int) string {
	sign := "+"
	if secs < 0 {
		sign, secs = "-", -secs
	}
	s := sign + strconv.Itoa(secs/3600)
	if m := secs % 3600 / 60; m != 0 {
		s += fmt.Sprintf(":%02d", m)
	}
	return s
}

func tzLabel(name string, loc *time.Location, t *i18n.Messages) string {
	_, off := time.Now().In(loc).Zone()
	utc := "UTC" + formatOffset(off)
	if off == 0 {
		utc = "UTC"
	}
	for _, p := range t.TzPresets {
		if p.Name == name {
			return p.Label + " (" + utc + ")"
		}
	}
	if name == utc {
		return name
	}
	return name + " (" + utc + ")"
}

func tzKeyboard(t *i18n.Messages) *telegram.InlineKeyboardMarkup {
	const perRow = 2
	var rows [][]telegram.InlineKeyboardButton
	for i, p := range t.TzPresets {
		if i%perRow == 0 {
			rows = append(rows, nil)
		}
		label := p.Label
		if loc, err := time.LoadLocation(p.Name); err == nil {
			label = tzLabel(p.Name, loc, t)
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], telegram.InlineKeyboardButton{
			Text:         label,
			CallbackData: tzCallbackPrefix + p.Name,
		})
	}
	return &telegram.InlineKeyboardMarkup{InlineKeyboard: rows}
}
