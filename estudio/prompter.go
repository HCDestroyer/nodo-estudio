package estudio

import (
	"slices"
	"strings"
	"time"
)

// GraphicWords is a text that is shown page by page: the words of a song, verses, questions.
const GraphicWords = "words"

// turnPage goes to a page, or some further.
func (g *Graphic) turnPage(n int, by bool) error {
	if g.Kind != GraphicWords {
		return ErrNotFound
	}
	if by {
		n += g.Page
	}
	g.Page = clamp(n, 0, max(0, len(g.Pages)-1))
	return nil
}

func (g *Graphic) checkPages() error {
	if g.Kind != GraphicWords {
		g.Pages, g.Page = nil, 0
		return nil
	}
	out := []string{}
	for _, p := range g.Pages {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
		if len(p) > 800 {
			return ErrInvalid
		}
	}
	if len(out) == 0 || len(out) > 400 {
		return ErrInvalid
	}
	g.Pages, g.Page = out, clamp(g.Page, 0, len(out)-1)
	return nil
}

// Prompter is the text that is read in front of the camera. It moves by itself: what is kept is where it was at a moment,
// so every screen shows the same line.
type Prompter struct {
	Show   bool    `json:"show"` // it is used in this panel
	Text   string  `json:"text"`
	On     bool    `json:"on"`
	Pos    float64 `json:"pos"`   // in heights of its letter
	At     int64   `json:"at"`    // when it was there, in milliseconds
	Speed  int     `json:"speed"` // tenths of a letter's height each second
	Size   int     `json:"size"`  // percent of the height of the screen
	Mirror bool    `json:"mirror"`
}

func firstPrompter() Prompter { return Prompter{Speed: 8, Size: 11} }

func (p *Prompter) check() {
	if len(p.Text) > 200_000 {
		p.Text = strings.ToValidUTF8(p.Text[:200_000], "")
	}
	p.Speed, p.Size, p.Pos = clamp(p.Speed, 2, 40), clamp(p.Size, 5, 25), clamp(p.Pos, 0, 100_000)
}

func (p *Prompter) now(at time.Time) float64 {
	if !p.On {
		return p.Pos
	}
	return p.Pos + float64(max(0, at.UnixMilli()-p.At))/1000*float64(p.Speed)/10
}

// SetPrompter keeps the text and how it is seen. It goes on from where it was.
func (s *Studio) SetPrompter(p Prompter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now, old := time.Now(), &s.set.Prompter
	p.On, p.Pos, p.At = old.On && p.Show, old.now(now), now.UnixMilli()
	p.check()
	s.set.Prompter = p
	s.keep()
}

// Prompt moves it: run, step, speed and start.
func (s *Studio) Prompt(what string, n int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now, p := time.Now(), &s.set.Prompter
	p.Pos, p.At = p.now(now), now.UnixMilli()
	switch what {
	case "run":
		p.On = n != 0
	case "step":
		p.Pos += float64(n)
	case "speed":
		p.Speed += n
	case "start":
		p.Pos, p.On = 0, false
	default:
		return ErrInvalid
	}
	p.check()
	s.keep()
	return nil
}

// Setup is what a new panel begins with, for a kind of program.
type Setup struct {
	Graphics []Graphic `json:"graphics"`
	Replay   bool      `json:"replay"`
	Prompter bool      `json:"prompter"`
	Way      string    `json:"way"`
}

func (u *Setup) into(p *Panel, dir string) error {
	if u == nil {
		return nil
	}
	if len(u.Graphics) > MaxGraphics {
		return ErrFull
	}
	p.Graphics = []Graphic{}
	for _, g := range slices.Clone(u.Graphics) {
		g.ID = random(8)
		if err := g.check(dir); err != nil {
			return err
		}
		p.Graphics = append(p.Graphics, g)
	}
	p.Replay.On, p.Prompter.Show, p.Auto.Cameras.Way = u.Replay, u.Prompter, u.Way
	return nil
}
