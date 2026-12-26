package main

import (
	"testing"
	"time"
)

func TestTheGuardHears(t *testing.T) {
	type step struct {
		word  string // "." is a second without a word
		times int
	}
	for name, x := range map[string]struct {
		steps []step
		gone  bool
		want  string
	}{
		"closed by the person":       {[]step{{"live", 3}, {"bye", 1}}, true, ""},
		"falls while on air":         {[]step{{"idle", 2}, {"live", 3}}, true, "fell"},
		"falls while idle":           {[]step{{"live", 3}, {"idle", 1}}, true, ""},
		"freezes while on air":       {[]step{{"live", 2}, {".", 30}}, false, "frozen"},
		"slow but alive":             {[]step{{"live", 1}, {".", 20}, {"live", 1}, {".", 20}, {"bye", 1}}, false, ""},
		"freezes while idle":         {[]step{{"idle", 1}, {".", 60}, {"bye", 1}}, false, ""},
		"never said anything":        {nil, true, ""},
		"the computer slept an hour": {[]step{{"live", 1}, {"sleep", 1}, {".", 10}, {"bye", 1}}, false, ""},
	} {
		words, tick, now := make(chan string), make(chan time.Time), time.Unix(1000, 0)
		got := make(chan string, 1)
		clock := make(chan time.Time, 1)
		clock <- now
		at := func() time.Time { v := <-clock; clock <- v; return v }
		pass := func(d time.Duration) { v := <-clock; clock <- v.Add(d) }
		go func() { got <- hear(words, tick, at) }()
		end := ""
		ended := false
		send := func(f func() bool) {
			if !ended && !f() {
				ended = true
			}
		}
		for _, s := range x.steps {
			for range s.times {
				d := time.Second
				if s.word == "sleep" {
					d = time.Hour
				}
				pass(d)
				send(func() bool {
					select {
					case tick <- time.Time{}:
						return true
					case end = <-got:
						return false
					}
				})
				if s.word != "." && s.word != "sleep" {
					send(func() bool {
						select {
						case words <- s.word:
							return true
						case end = <-got:
							return false
						}
					})
				}
			}
		}
		if x.gone && !ended {
			close(words)
		}
		if !ended {
			select {
			case end = <-got:
			case <-time.After(2 * time.Second):
				t.Fatalf("%s: it goes on hearing", name)
			}
		}
		if end != x.want {
			t.Errorf("%s: %q", name, end)
		}
	}
}
