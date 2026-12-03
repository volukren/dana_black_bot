package ufc

import (
	"context"
	"time"
)

type State string

const (
	StatePre  State = "pre"
	StateIn   State = "in"
	StatePost State = "post"
)

const (
	SegmentEarlyPrelims = "early_prelims"
	SegmentPrelims      = "prelims"
	SegmentMain         = "main"
)

type EventSummary struct {
	ID    string
	Name  string
	Start time.Time
	State State
}

type Event struct {
	ID       string
	Name     string
	Start    time.Time
	Segments []Segment
}

type Segment struct {
	Key    string
	Name   string
	Start  time.Time
	Fights []Fight
}

type Fight struct {
	ID           string
	Order        int
	WeightClass  string
	Note         string
	State        State
	Round        int
	Clock        string
	Red, Blue    Fighter
	Winner       int
	Method       string
	MethodDetail string
}

type Fighter struct {
	Name   string
	Record string
}

func (s Segment) MainFight() (Fight, bool) {
	for _, f := range s.Fights {
		if f.Order == 1 {
			return f, true
		}
	}
	return Fight{}, false
}

func (s Segment) Started() bool {
	for _, f := range s.Fights {
		if f.State == StateIn || f.State == StatePost {
			return true
		}
	}
	return false
}

func (e Event) Segment(key string) (Segment, bool) {
	for _, s := range e.Segments {
		if s.Key == key {
			return s, true
		}
	}
	return Segment{}, false
}

func (e Event) Finished() bool {
	n := 0
	for _, s := range e.Segments {
		for _, f := range s.Fights {
			n++
			if f.State != StatePost {
				return false
			}
		}
	}
	return n > 0
}

type Provider interface {
	Schedule(ctx context.Context, from, to time.Time) ([]EventSummary, error)
	Event(ctx context.Context, id string) (Event, error)
}
