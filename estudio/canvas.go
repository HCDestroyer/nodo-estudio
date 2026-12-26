package estudio

import (
	"slices"
	"strings"
	"time"
)

// GraphicCanvas is a design made of layers. When one of them is the program, the program shrinks to it while the design is
// on, and what is under that layer is seen around it: that is the advertising in an L.
const GraphicCanvas = "canvas"

// Kinds of layer.
const (
	LayerProgram = "program"
	LayerBox     = "box"
	LayerMedia   = "media" // pictures and videos, one after another
	LayerText    = "text"
	LayerQR      = "qr"
)

// Layer is one of a design. The first is the one at the bottom. Its place is in percent of the picture.
type Layer struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Kind    string  `json:"kind"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	W       float64 `json:"w"`
	H       float64 `json:"h"`
	Hidden  bool    `json:"hidden"`
	Locked  bool    `json:"locked"`
	Opacity int     `json:"opacity"`
	Radius  float64 `json:"radius"` // percent of the height of the picture
	Color   string  `json:"color"`
	Fit     string  `json:"fit"` // cover or contain
	Items   []Item  `json:"items"`
	Text    string  `json:"text"` // the words, or what the code opens
	Font    string  `json:"font"`
	Bold    bool    `json:"bold"`
	Align   string  `json:"align"`
	Size    float64 `json:"size"` // of the words: percent of the height of the picture
}

const (
	maxLayers  = 40
	maxDesigns = 100
)

func (l *Layer) check() error {
	l.Name, l.Text = strings.TrimSpace(l.Name), strings.TrimSpace(l.Text)
	if !slices.Contains([]string{LayerProgram, LayerBox, LayerMedia, LayerText, LayerQR}, l.Kind) || len(l.Name) > 80 || len(l.Text) > 600 || len(l.Items) > 60 {
		return ErrInvalid
	}
	if l.ID == "" || len(l.ID) > 20 {
		l.ID = random(6)
	}
	l.W, l.H = clamp(l.W, 1, 200), clamp(l.H, 1, 200)
	l.X, l.Y = clamp(l.X, 1-l.W, 99), clamp(l.Y, 1-l.H, 99)
	l.Opacity, l.Radius, l.Size = clamp(l.Opacity, 0, 100), clamp(l.Radius, 0, 50), clamp(l.Size, 1, 60)
	if !aColor.MatchString(l.Color) {
		l.Color = "#ffffff"
	}
	if l.Fit != "cover" {
		l.Fit = "contain"
	}
	if !slices.Contains(fonts, l.Font) {
		l.Font = "modern"
	}
	if l.Align != "left" && l.Align != "right" {
		l.Align = "center"
	}
	if l.Kind == LayerProgram { // what is not in the picture cannot be on air
		l.W, l.H = clamp(l.W, 10, 100), clamp(l.H, 10, 100)
		l.X, l.Y = clamp(l.X, 0, 100-l.W), clamp(l.Y, 0, 100-l.H)
	}
	if l.Kind != LayerMedia || l.Items == nil {
		l.Items = []Item{}
	}
	return nil
}

func (g *Graphic) checkLayers(dir string) error {
	if len(g.Layers) == 0 || len(g.Layers) > maxLayers {
		return ErrInvalid
	}
	g.Layers = slices.Clone(g.Layers)
	programs, ids := 0, map[string]bool{}
	for i := range g.Layers {
		l := &g.Layers[i]
		if err := l.check(); err != nil {
			return err
		}
		if ids[l.ID] {
			l.ID = random(6)
		}
		ids[l.ID] = true
		if l.Kind == LayerProgram {
			programs++
		}
		if err := checkItems(l.Items, dir); err != nil {
			return err
		}
	}
	if programs > 1 {
		return ErrInvalid
	}
	return nil
}

// program is the layer where the program goes, or nil when the design leaves it as it is.
func (g *Graphic) program() *Layer {
	if g.Kind == GraphicCanvas {
		for i := range g.Layers {
			if l := &g.Layers[i]; l.Kind == LayerProgram && !l.Hidden {
				return l
			}
		}
	}
	return nil
}

// media are all the files of a graphic.
func (g *Graphic) media() []Item {
	out := slices.Clone(g.Items)
	for _, l := range g.Layers {
		out = append(out, l.Items...)
	}
	if c := g.Score; c != nil {
		for _, t := range []Team{c.Home, c.Away} {
			if t.Logo != nil {
				out = append(out, *t.Logo)
			}
		}
	}
	return out
}

// turn says whether a design that is on is to be seen now: some come every so many minutes.
func (g *Graphic) turn(now, since time.Time) bool {
	if g.Kind != GraphicCanvas || g.EveryMin == 0 || g.Seconds == 0 {
		return true
	}
	seen := time.Duration(g.Seconds) * time.Second
	return now.Sub(since)%(time.Duration(g.EveryMin)*time.Minute+seen) < seen
}

// framed is the design that holds the program now, if any.
func (s *Settings) framed(now time.Time, since map[string]time.Time) *Graphic {
	for i := range s.Graphics {
		if g := &s.Graphics[i]; g.On && g.program() != nil && g.turn(now, since[g.ID]) {
			return g
		}
	}
	return nil
}
