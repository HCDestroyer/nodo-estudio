package estudio

import (
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	GraphicScore = "score" // two teams, their points and the time
	GraphicTimer = "timer" // a stopwatch or a countdown
)

// Team is one side of a scoreboard.
type Team struct {
	Name   string `json:"name"`
	Color  string `json:"color"`
	Points int    `json:"points"`
	Extra  int    `json:"extra"` // fouls or sets, as the sport has it
	Logo   *Item  `json:"logo,omitempty"`
}

// Score is what a scoreboard says. The words of the periods are of the page: here it is only which one.
type Score struct {
	Sport  string `json:"sport"`
	Home   Team   `json:"home"`
	Away   Team   `json:"away"`
	Period int    `json:"period"`
	Added  int    `json:"added"` // minutes the referee adds
	Timed  bool   `json:"timed"` // the time is seen
	// The sponsors, that are the pictures of the graphic.
	AdWay   string `json:"adWay"`   // below, side, turn (in the place of the score now and then) or none
	AdEvery int    `json:"adEvery"` // minutes, for turn
	AdGoal  bool   `json:"adGoal"`  // one comes when a team scores
	AdWord  string `json:"adWord"`  // over it: Patrocina
}

// Watch is a stopwatch. It is kept as the moment it began, so it goes on by itself even if the program falls.
type Watch struct {
	On     bool  `json:"on"`
	Ms     int64 `json:"ms"` // what had gone by when it was started or stopped
	At     int64 `json:"at"` // when it was started, in milliseconds
	Down   bool  `json:"down"`
	Length int   `json:"length"` // seconds from which it counts down
}

const maxWatch = 100 * 60 * 60 * 1000

// gone is how much has gone by.
func (w *Watch) gone(now time.Time) int64 {
	if !w.On {
		return w.Ms
	}
	return clamp(w.Ms+max(0, now.UnixMilli()-w.At), 0, maxWatch)
}

func (w *Watch) run(on bool, now time.Time) {
	w.Ms, w.At, w.On = w.gone(now), now.UnixMilli(), on
}

// put leaves it saying some seconds.
func (w *Watch) put(sec int, now time.Time) {
	ms := int64(clamp(sec, 0, maxWatch/1000)) * 1000
	if w.Down {
		ms = max(0, int64(w.Length)*1000-ms)
	}
	w.Ms, w.At = ms, now.UnixMilli()
}

var aSport = regexp.MustCompile(`^[a-z]{1,20}$`)

func (t *Team) check(dir string) error {
	t.Name = strings.TrimSpace(t.Name)
	if len(t.Name) > 60 {
		return ErrInvalid
	}
	if !aColor.MatchString(t.Color) {
		t.Color = "#1f6feb"
	}
	t.Points, t.Extra = clamp(t.Points, 0, 999), clamp(t.Extra, 0, 99)
	if t.Logo == nil {
		return nil
	}
	return checkItems([]Item{*t.Logo}, dir)
}

// checkScore tidies what a scoreboard or a stopwatch has.
func (g *Graphic) checkScore(dir string) error {
	if g.Kind != GraphicScore {
		g.Score = nil
	}
	if g.Kind != GraphicScore && g.Kind != GraphicTimer {
		g.Watch = nil
		return nil
	}
	if g.Watch == nil {
		return ErrInvalid
	}
	w := *g.Watch // it may be shared with a state that was given out
	w.Length = clamp(w.Length, 0, maxWatch/1000)
	w.Ms = clamp(w.Ms, 0, maxWatch)
	g.Watch = &w
	if g.Kind == GraphicTimer {
		return nil
	}
	if g.Score == nil || !aSport.MatchString(g.Score.Sport) {
		return ErrInvalid
	}
	c := *g.Score
	c.Period, c.Added = clamp(c.Period, 0, 30), clamp(c.Added, 0, 30)
	if !slices.Contains([]string{"below", "side", "turn"}, c.AdWay) {
		c.AdWay = ""
	}
	c.AdEvery = clamp(c.AdEvery, 1, 60)
	if c.AdWord = strings.TrimSpace(c.AdWord); len(c.AdWord) > 60 {
		return ErrInvalid
	}
	g.Score = &c
	if err := c.Home.check(dir); err != nil {
		return err
	}
	if err := c.Away.check(dir); err != nil {
		return err
	}
	return nil
}

// keepScore leaves in a graphic that was edited how the game goes: it went on while someone was writing the names.
func (g *Graphic) keepScore(old *Graphic) {
	if g.Watch != nil && old.Watch != nil && g.Watch.Down == old.Watch.Down && g.Watch.Length == old.Watch.Length {
		w := *old.Watch
		g.Watch = &w
	}
	if g.Score != nil && old.Score != nil && g.Score.Sport == old.Score.Sport {
		c := *g.Score
		c.Home.Points, c.Home.Extra, c.Away.Points, c.Away.Extra = old.Score.Home.Points, old.Score.Home.Extra, old.Score.Away.Points, old.Score.Away.Extra
		c.Period, c.Added = old.Score.Period, old.Score.Added
		g.Score = &c
	}
}

// play changes how the game goes. n is how much, or which; sec is the time a period begins with, or less than 0.
func (g *Graphic) play(what string, n, sec int, now time.Time) error {
	if what == "page" || what == "turn" {
		return g.turnPage(n, what == "turn")
	}
	if g.Watch == nil {
		return ErrNotFound
	}
	w := *g.Watch
	switch what {
	case "clock":
		if on := n != 0; on != w.On {
			w.run(on, now)
		}
		g.Watch = &w
		return nil
	case "time":
		w.put(sec, now)
		g.Watch = &w
		return nil
	}
	if g.Score == nil {
		return ErrNotFound
	}
	c := *g.Score
	add := func(v *int, most int) { *v = clamp(*v+clamp(n, -most, most), 0, most) }
	switch what {
	case "home":
		add(&c.Home.Points, 999)
	case "away":
		add(&c.Away.Points, 999)
	case "homeExtra":
		add(&c.Home.Extra, 99)
	case "awayExtra":
		add(&c.Away.Extra, 99)
	case "added":
		add(&c.Added, 30)
	case "period":
		c.Period, c.Added = clamp(n, 0, 30), 0
		if sec >= 0 {
			w.On = false
			w.put(sec, now)
		}
	case "zero":
		c.Home.Points, c.Home.Extra, c.Away.Points, c.Away.Extra, c.Period, c.Added = 0, 0, 0, 0, 0, 0
		w.On = false
		w.put(max(0, sec), now)
	default:
		return ErrInvalid
	}
	g.Score, g.Watch = &c, &w
	return nil
}
