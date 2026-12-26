package estudio

import (
	"slices"
	"time"
)

// Ways the cameras change by themselves.
const (
	WayTime  = ""      // each one has its time
	WayBeat  = "beat"  // with the music
	WayVoice = "voice" // the one who speaks
)

// Voice says which take shows who speaks in a microphone.
type Voice struct {
	Mic  string `json:"mic"`
	Take string `json:"take"`
}

const (
	speaks    = -40 // dB
	louder    = 6   // than the others, or it is only heard from afar
	musicFrom = -45
	hushAfter = 8 * time.Second  // of silence, before everyone is shown
	beatMost  = 30 * time.Second // without a beat, the camera changes anyway
)

// ear decides from the sound when to change the camera.
type ear struct {
	// Music: how loud it has been, slowly, and the last beat.
	mean float64
	beat time.Time
	// Voices: who has been the loudest in the last looks, and when each one spoke.
	who    []string
	spoke  map[string]time.Time
	silent time.Time
}

// hits says whether a beat came: the sound jumps over how loud it was.
func (e *ear) hits(db float64, now time.Time) bool {
	if e.mean == 0 {
		e.mean = db
	}
	over := db - e.mean
	k := 0.12
	if over > 0 {
		k = 0.25
	}
	e.mean += over * k
	if db < musicFrom || over < 3 || now.Sub(e.beat) < 250*time.Millisecond {
		return false
	}
	e.beat = now
	return true
}

// speaker says who has to be seen: a microphone, "*" for everyone, or "" when it stays as it is.
func (e *ear) speaker(db map[string]float64, now time.Time) string {
	if e.spoke == nil {
		e.spoke, e.silent = map[string]time.Time{}, now
	}
	best, second, top := "", -200.0, -200.0
	for _, id := range slices.Sorted(keysOf(db)) {
		if v := db[id]; v > top {
			best, second, top = id, top, v
		} else {
			second = max(second, v)
		}
	}
	if top < speaks {
		best = ""
	} else {
		e.silent = now
		if top-second < louder {
			best = "*" // two at once, or the same voice in both
		}
	}
	if e.who = append(e.who, best); len(e.who) > 8 {
		e.who = e.who[1:]
	}
	if now.Sub(e.silent) > hushAfter {
		return "*"
	}
	count := map[string]int{}
	for _, w := range e.who {
		count[w]++
	}
	for _, id := range slices.Sorted(keysOf(count)) {
		if id == "" || id == "*" || count[id] < 5 {
			continue
		}
		e.spoke[id] = now
		for other, at := range e.spoke {
			if other != id && now.Sub(at) < 2*time.Second && now.Sub(at) > 0 { // they answer each other quickly
				return "*"
			}
		}
		return id
	}
	if count["*"] >= 6 {
		return "*"
	}
	return ""
}

func keysOf[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// voice finds the take of who speaks; everyone is seen in the wide one, if there is.
func (c *Cameras) voice(who string) string {
	if who == "*" {
		return c.Wide
	}
	for _, v := range c.Voices {
		if v.Mic == who {
			return v.Take
		}
	}
	return ""
}

func (c *Cameras) checkWay(hasTake, hasMic func(string) bool) {
	if c.Way != WayBeat && c.Way != WayVoice {
		c.Way = WayTime
	}
	if c.LeastSec == 0 {
		c.LeastSec = 3
	}
	c.LeastSec = clamp(c.LeastSec, 1, 30)
	if c.Wide != "" && !hasTake(c.Wide) {
		c.Wide = ""
	}
	out, seen := []Voice{}, map[string]bool{}
	for _, v := range c.Voices {
		if hasTake(v.Take) && hasMic(v.Mic) && !seen[v.Mic] {
			out = append(out, v)
		}
		seen[v.Mic] = true
	}
	c.Voices = out
}

// ready says whether there is something to change between.
func (c *Cameras) ready() bool {
	if c.Way == WayVoice {
		return len(c.Voices) > 1 || len(c.Voices) == 1 && c.Wide != ""
	}
	return len(c.Steps) > 1
}
