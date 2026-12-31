package estudio

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Entry is something that goes on air by itself for a while: a file, or a take.
type Entry struct {
	Take    string `json:"take,omitempty"`
	Input   int    `json:"input,omitempty"` // a camera of the ATEM
	File    string `json:"file,omitempty"`
	Name    string `json:"name,omitempty"` // of the file
	Seconds int    `json:"seconds"`        // a video lasts what it lasts; a take of a list with 0 stays until the next block
}

// Cameras is a plan to change from one take, or one camera of the ATEM, to another.
type Cameras struct {
	Steps    []Entry `json:"steps"`
	Random   bool    `json:"random"`
	Cut      bool    `json:"cut"`
	Way      string  `json:"way"`
	Voices   []Voice `json:"voices"`
	Wide     string  `json:"wide"`     // where everyone is seen
	LeastSec int     `json:"leastSec"` // with the music or the voices: how long each one stays, at least
	// WideInput is the camera of the ATEM where everyone is seen, in the place of Wide.
	WideInput int  `json:"wideInput,omitempty"`
	RestSec   int  `json:"restSec"` // when the same one speaks for so long, everyone is shown for a moment; 0 is never
	BackSec   int  `json:"backSec"` // after somebody changes by hand, it goes on by itself; 0 is when it is told to
	Vary      bool `json:"vary"`    // the times are not always the same
}

// List is what a channel plays, in its order and again from the beginning.
type List struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Random bool    `json:"random"`
	Items  []Entry `json:"items"`
}

// Block starts a list at a time of some days of the week. With no list, the channel rests with the waiting screen.
type Block struct {
	Days []int  `json:"days"` // 0 is Sunday
	At   string `json:"at"`   // 15:04
	List string `json:"list"`
}

// Channel plays lists by itself, all day.
type Channel struct {
	Lists  []List  `json:"lists"`
	List   string  `json:"list"` // the one that plays when there are no blocks
	Blocks []Block `json:"blocks"`
	Exact  bool    `json:"exact"` // a block does not wait for what is on air to end
	Fade   bool    `json:"fade"`
}

// Ads are played by hand, or by the channel now and then.
type Ads struct {
	Items    []Entry `json:"items"`
	EveryMin int     `json:"everyMin"` // 0 is only by hand
	Count    int     `json:"count"`    // how many each time
}

// Auto is what the studio can do by itself.
type Auto struct {
	Cameras Cameras `json:"cameras"` // among the scenes
	Mixer   Cameras `json:"mixer"`   // among the cameras of the ATEM
	Both    Cameras `json:"both"`    // among all of them
	Channel Channel `json:"channel"`
	Ads     Ads     `json:"ads"`
	On      bool    `json:"on"` // the channel was on: it goes on when the program starts again
}

var (
	rolls = []string{".mp4", ".webm", ".mov", ".mkv", ".avi", ".ts", ".m4v"}
	stays = []string{".png", ".apng", ".jpg", ".jpeg", ".gif", ".webp", ".bmp"}
	aTime = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
)

func (e Entry) video() bool {
	return slices.Contains(rolls, strings.ToLower(filepath.Ext(e.File)))
}

const maxInput = 0xffff

func (e Entry) check(open bool) (Entry, bool) {
	if e.Input != 0 {
		return Entry{Input: e.Input, Seconds: clamp(e.Seconds, 1, 24*3600)}, e.Input > 0 && e.Input <= maxInput && e.File == ""
	}
	if e.File != "" {
		e.Take = ""
		if !filepath.IsAbs(e.File) || !e.video() && !slices.Contains(stays, strings.ToLower(filepath.Ext(e.File))) {
			return e, false
		}
		if e.Name = strings.TrimSpace(e.Name); e.Name == "" || len(e.Name) > 200 {
			e.Name = strings.TrimSuffix(filepath.Base(e.File), filepath.Ext(e.File))
		}
		if e.video() {
			e.Seconds = 0
		} else {
			e.Seconds = clamp(e.Seconds, 2, 3600)
		}
		return e, true
	}
	e.Name = ""
	if open && e.Seconds == 0 {
		return e, e.Take != ""
	}
	e.Seconds = clamp(e.Seconds, 1, 24*3600)
	return e, e.Take != ""
}

// check tidies it all. What names a take or a list that is gone is left out.
func (a *Auto) check(has, mic func(id string) bool) error {
	tidy := func(in []Entry, open, takes bool, most int) ([]Entry, error) {
		out := []Entry{}
		if len(in) > most {
			return nil, ErrFull
		}
		for _, e := range in {
			e, ok := e.check(open)
			if !ok {
				return nil, ErrFile
			}
			if e.Input != 0 && !takes || e.Take != "" && (!takes || !has(e.Take)) {
				continue
			}
			out = append(out, e)
		}
		return out, nil
	}
	var err error
	for _, p := range []struct {
		c             *Cameras
		scenes, mixer bool
	}{{&a.Cameras, true, false}, {&a.Mixer, false, true}, {&a.Both, true, true}} {
		if p.c.Steps, err = tidy(p.c.Steps, false, true, 100); err != nil {
			return err
		}
		p.c.Steps = slices.DeleteFunc(p.c.Steps, func(e Entry) bool { return e.File != "" })
		p.c.checkWay(has, mic)
		p.c.only(p.scenes, p.mixer)
	}
	if a.Ads.Items, err = tidy(a.Ads.Items, false, false, 200); err != nil {
		return err
	}
	a.Ads.EveryMin, a.Ads.Count = clamp(a.Ads.EveryMin, 0, 240), clamp(a.Ads.Count, 1, 20)
	c := &a.Channel
	if len(c.Lists) > 60 || len(c.Blocks) > 300 {
		return ErrFull
	}
	if c.Lists = slices.Clone(c.Lists); c.Lists == nil {
		c.Lists = []List{}
	}
	known := map[string]bool{}
	for i := range c.Lists {
		l := &c.Lists[i]
		if l.Name = strings.TrimSpace(l.Name); l.Name == "" || len(l.Name) > 80 || known[l.ID] {
			return ErrInvalid
		}
		if l.ID == "" {
			l.ID = random(8)
		}
		known[l.ID] = true
		if l.Items, err = tidy(l.Items, true, true, 1000); err != nil {
			return err
		}
		l.Items = slices.DeleteFunc(l.Items, func(e Entry) bool { return e.Input != 0 })
	}
	if !known[c.List] {
		c.List = ""
		if len(c.Lists) > 0 {
			c.List = c.Lists[0].ID
		}
	}
	blocks := []Block{}
	for _, b := range c.Blocks {
		if !aTime.MatchString(b.At) {
			return ErrInvalid
		}
		b.Days = slices.DeleteFunc(slices.Compact(slices.Sorted(slices.Values(b.Days))), func(d int) bool { return d < 0 || d > 6 })
		if len(b.Days) > 0 && (b.List == "" || known[b.List]) {
			blocks = append(blocks, b)
		}
	}
	slices.SortStableFunc(blocks, func(x, y Block) int { return strings.Compare(x.At, y.At) })
	c.Blocks = blocks
	return nil
}

func (c *Channel) list(id string) *List {
	for i := range c.Lists {
		if c.Lists[i].ID == id {
			return &c.Lists[i]
		}
	}
	return nil
}

// now says which list goes at a moment and when its block began; the last block of a week goes on until the first of the
// next one.
func (c *Channel) now(at time.Time) (list string, since time.Time) {
	if len(c.Blocks) == 0 {
		return c.List, time.Time{}
	}
	for back := range 8 {
		day := time.Date(at.Year(), at.Month(), at.Day()-back, 0, 0, 0, 0, at.Location())
		found := false
		for _, b := range c.Blocks {
			if !slices.Contains(b.Days, int(day.Weekday())) {
				continue
			}
			if from := b.on(day); !from.After(at) && !from.Before(since) {
				list, since, found = b.List, from, true
			}
		}
		if found {
			return list, since
		}
	}
	return c.List, time.Time{}
}

func (b Block) on(day time.Time) time.Time {
	t, _ := time.Parse("15:04", b.At)
	return time.Date(day.Year(), day.Month(), day.Day(), t.Hour(), t.Minute(), 0, 0, day.Location())
}

// next is when another block begins; zero when there is none.
func (c *Channel) next(at time.Time) time.Time {
	var first time.Time
	for ahead := range 8 {
		day := time.Date(at.Year(), at.Month(), at.Day()+ahead, 0, 0, 0, 0, at.Location())
		for _, b := range c.Blocks {
			if from := b.on(day); slices.Contains(b.Days, int(day.Weekday())) && from.After(at) && (first.IsZero() || from.Before(first)) {
				first = from
			}
		}
		if !first.IsZero() {
			break
		}
	}
	return first
}
