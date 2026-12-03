package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"dana_black_bot/internal/espn"
	"dana_black_bot/internal/i18n"
	"dana_black_bot/internal/notify"
	"dana_black_bot/internal/ufc"
)

func main() {
	eventID := flag.String("event", "", "ESPN event ID (default: nearest upcoming)")
	tz := flag.String("tz", "UTC", "time zone for displayed times")
	langFlag := flag.String("lang", "ru", "message language")
	flag.Parse()

	lang, ok := i18n.Parse(*langFlag)
	if !ok {
		log.Fatalf("unsupported language %q, available: %v", *langFlag, i18n.All)
	}

	loc, err := time.LoadLocation(*tz)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := espn.New()

	if *eventID == "" {
		now := time.Now()
		events, err := c.Schedule(ctx, now.Add(-24*time.Hour), now.Add(60*24*time.Hour))
		if err != nil {
			log.Fatal(err)
		}
		for _, e := range events {
			fmt.Printf("%s  %-8s %s  %s\n", e.ID, e.State, e.Start.In(loc).Format("02.01 15:04"), e.Name)
			if *eventID == "" && e.State != ufc.StatePost {
				*eventID = e.ID
			}
		}
		if *eventID == "" {
			log.Fatal("no upcoming events")
		}
		fmt.Println()
	}

	ev, err := c.Event(ctx, *eventID)
	if err != nil {
		log.Fatal(err)
	}
	rules := notify.Rules{ReminderLead: time.Hour, Loc: loc}

	moments := []time.Time{ev.Start.Add(-time.Hour), time.Now()}
	seen := map[string]bool{}
	for _, at := range moments {
		for _, n := range rules.Evaluate(ev, at) {
			if seen[n.Key] {
				continue
			}
			seen[n.Key] = true
			fmt.Printf("===== %s =====\n%s\n\n", n.Key, n.Text(nil, lang))
		}
	}
}
