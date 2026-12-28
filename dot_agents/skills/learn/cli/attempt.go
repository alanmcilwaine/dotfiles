package main

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"
)

type Kind string

type Result string

const (
	procedural Kind = "procedural"
	analogous  Kind = "analogous"
	conceptual Kind = "conceptual"
	evidence   Kind = "evidence"
	reference  Kind = "reference"

	pass Result = "pass"
	miss Result = "miss"

	sessionSize = 5
)

var (
	kinds    = []Kind{procedural, analogous, conceptual, evidence, reference}
	waitDays = []int{1, 3, 7, 21, 60}
	slug     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

type Attempt struct {
	At           time.Time `json:"at"`
	Topic        string    `json:"topic"`
	Gap          string    `json:"gap"`
	Kind         Kind      `json:"kind"`
	Question     string    `json:"question"`
	Answer       string    `json:"answer"`
	Result       Result    `json:"result"`
	NextQuestion string    `json:"next_question"`
}

// Validate reports every problem that would stop the attempt being scheduled.
func (a Attempt) Validate() error {
	var problems []error
	if !slug.MatchString(a.Topic) {
		problems = append(problems, fmt.Errorf("topic %q is not lower-case words joined by hyphens", a.Topic))
	}
	if !slug.MatchString(a.Gap) {
		problems = append(problems, fmt.Errorf("gap %q is not lower-case words joined by hyphens", a.Gap))
	}
	if !slices.Contains(kinds, a.Kind) {
		problems = append(problems, fmt.Errorf("kind %q is not one of %v", a.Kind, kinds))
	}
	if a.Result != pass && a.Result != miss {
		problems = append(problems, fmt.Errorf("result %q is not pass or miss", a.Result))
	}
	if a.Question == "" {
		problems = append(problems, errors.New("question is empty"))
	}
	if a.NextQuestion == "" {
		problems = append(problems, errors.New("next_question is empty"))
	}
	return errors.Join(problems...)
}

type gapKey struct {
	topic string
	gap   string
}

type schedule struct {
	latest  Attempt
	lastDay time.Time
	passes  int
}

func (s schedule) finished() bool {
	return s.passes >= len(waitDays)
}

func (s schedule) dueDay() time.Time {
	return s.lastDay.AddDate(0, 0, waitDays[s.passes])
}

func (s schedule) add(a Attempt, loc *time.Location) schedule {
	day := startOfDay(a.At, loc)
	s.latest = a
	if day.Equal(s.lastDay) {
		return s
	}
	s.lastDay = day
	s.passes++
	if a.Result == miss {
		s.passes = 0
	}
	return s
}

// Due returns the latest attempt at each gap to ask about today.
func Due(log []Attempt, now time.Time) []Attempt {
	schedules := map[gapKey]schedule{}
	for _, a := range log {
		key := gapKey{topic: a.Topic, gap: a.Gap}
		schedules[key] = schedules[key].add(a, now.Location())
	}

	today := startOfDay(now, now.Location())
	var due []schedule
	for _, s := range schedules {
		if !s.finished() && !s.dueDay().After(today) {
			due = append(due, s)
		}
	}
	slices.SortFunc(due, func(a, b schedule) int {
		return cmp.Or(
			cmp.Compare(min(a.passes, 1), min(b.passes, 1)),
			a.dueDay().Compare(b.dueDay()),
			cmp.Compare(a.latest.Topic, b.latest.Topic),
			cmp.Compare(a.latest.Gap, b.latest.Gap),
		)
	})
	due = due[:min(len(due), sessionSize)]

	attempts := make([]Attempt, 0, len(due))
	for i := range due {
		attempts = append(attempts, due[(i+now.YearDay())%len(due)].latest)
	}
	return attempts
}

// ByTopic returns the attempts on one topic, oldest first.
func ByTopic(log []Attempt, topic string) []Attempt {
	matches := []Attempt{}
	for _, a := range log {
		if a.Topic == topic {
			matches = append(matches, a)
		}
	}
	return matches
}

// Topics returns the name of every topic in the log.
func Topics(log []Attempt) []string {
	names := make([]string, 0, len(log))
	for _, a := range log {
		names = append(names, a.Topic)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

func answeredToday(log []Attempt, now time.Time) bool {
	today := startOfDay(now, now.Location())
	return slices.ContainsFunc(log, func(a Attempt) bool {
		return startOfDay(a.At, now.Location()).Equal(today)
	})
}

func startOfDay(t time.Time, loc *time.Location) time.Time {
	year, month, day := t.In(loc).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, loc)
}
