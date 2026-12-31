package estudio

import (
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Kinds of graphic: what goes over the picture, whatever take is on air.
const (
	GraphicLower  = "lower"  // a lower third: a name and who it is
	GraphicLogo   = "logo"   // one picture
	GraphicAds    = "ads"    // pictures and videos, one after another
	GraphicTicker = "ticker" // words that run along the picture
	GraphicClock  = "clock"
	GraphicWeb    = "web" // a web page with a see-through background
)

// MaxGraphics is how many the library holds.
const MaxGraphics = 60

// Item is a picture or a video of a graphic. File is its name in the library's folder.
type Item struct {
	File    string `json:"file"`
	Name    string `json:"name"`
	Video   bool   `json:"video"`
	Seconds int    `json:"seconds"` // a video lasts what it lasts
}

// Graphic is one of the library. Its place is the share of the free room that is left at its left and above it: 0 is
// against the edge, 100 against the other and 50 in the middle, whatever its size, so it never leaves the picture.
type Graphic struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Kind     string   `json:"kind"`
	On       bool     `json:"on"`
	Style    string   `json:"style"`
	Title    string   `json:"title"`
	Subtitle string   `json:"subtitle"`
	Follow   bool     `json:"follow"` // a lower third with the words of the take on air
	Color    string   `json:"color"`
	Light    bool     `json:"light"`
	Font     string   `json:"font"`
	X        float64  `json:"x"`
	Y        float64  `json:"y"`
	Size     int      `json:"size"`    // words: 100 is as designed. Pictures and pages: share of the width
	Motion   string   `json:"motion"`  // how it comes and goes
	Seconds  int      `json:"seconds"` // it goes by itself; 0 stays
	EveryMin int      `json:"everyMin"`
	Items    []Item   `json:"items"`
	URL      string   `json:"url"`
	Layers   []Layer  `json:"layers,omitempty"` // of a design
	Score    *Score   `json:"score,omitempty"`
	Watch    *Watch   `json:"watch,omitempty"`
	Pages    []string `json:"pages,omitempty"` // of the words of a song
	Page     int      `json:"page,omitempty"`
}

var (
	motions  = []string{"fade", "slide-left", "slide-up", "zoom", "none"}
	fonts    = []string{"modern", "narrow", "serif"}
	aColor   = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	aStyle   = regexp.MustCompile(`^[a-z]{0,20}$`)
	pictures = []string{".png", ".apng", ".jpg", ".jpeg", ".gif", ".webp", ".svg"}
	videos   = []string{".mp4", ".webm"}
)

func firstGraphics() []Graphic {
	base := Graphic{Color: "#b8ff3d", Font: "modern", Size: 100, Motion: "slide-left", Items: []Item{}}
	names, clock := base, base
	names.ID, names.Name, names.Kind, names.Style, names.Follow, names.On, names.X, names.Y = "names", "Nombre de la escena", GraphicLower, "barra", true, true, 5, 90
	clock.ID, clock.Name, clock.Kind, clock.Style, clock.Motion, clock.X, clock.Y = "clock", "Reloj", GraphicClock, "caja", "fade", 96, 6
	return []Graphic{names, clock}
}

func clamp[T int | int64 | float64](v, low, high T) T { return min(max(v, low), high) }

// webAddress tidies the address of a page; without a scheme it is https.
func webAddress(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	if u, err := url.Parse(s); err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" || len(s) > 2000 {
		return "", ErrInvalid
	}
	return s, nil
}

// check tidies a graphic whose files are in dir already.
func (g *Graphic) check(dir string) error {
	g.Name, g.Title, g.Subtitle = strings.TrimSpace(g.Name), strings.TrimSpace(g.Title), strings.TrimSpace(g.Subtitle)
	if g.Name == "" || len(g.Name) > 80 || len(g.Title) > 600 || len(g.Subtitle) > 200 || !aStyle.MatchString(g.Style) {
		return ErrInvalid
	}
	if !aColor.MatchString(g.Color) {
		g.Color = "#b8ff3d"
	}
	if !slices.Contains(motions, g.Motion) {
		g.Motion = "fade"
	}
	if !slices.Contains(fonts, g.Font) {
		g.Font = "modern"
	}
	g.X, g.Y = clamp(g.X, 0, 100), clamp(g.Y, 0, 100)
	g.Seconds, g.EveryMin = clamp(g.Seconds, 0, 3600), clamp(g.EveryMin, 0, 240)
	g.Follow = g.Follow && g.Kind == GraphicLower
	low, high := 5, 100
	switch g.Kind {
	case GraphicLower, GraphicTicker, GraphicClock, GraphicScore, GraphicTimer, GraphicWords:
		low, high = 50, 200
	case GraphicLogo, GraphicAds:
		if len(g.Items) == 0 || len(g.Items) > 60 || g.Kind == GraphicLogo && len(g.Items) != 1 {
			return ErrInvalid
		}
	case GraphicWeb:
		var err error
		if g.URL, err = webAddress(g.URL); err != nil {
			return err
		}
	case GraphicCanvas:
		if err := g.checkLayers(dir); err != nil {
			return err
		}
	default:
		return ErrInvalid
	}
	if g.Kind != GraphicCanvas {
		g.Layers = nil
	}
	if err := g.checkScore(dir); err != nil {
		return err
	}
	if err := g.checkPages(); err != nil {
		return err
	}
	g.Size = clamp(g.Size, low, high)
	if g.Kind != GraphicLogo && g.Kind != GraphicAds && g.Kind != GraphicScore || g.Items == nil || len(g.Items) > 60 {
		g.Items = []Item{}
	}
	return checkItems(g.Items, dir)
}

// media copies to the library a file that is elsewhere in the computer: the original can be moved or deleted later.
func media(from, dir string) (Item, error) {
	ext := strings.ToLower(filepath.Ext(from))
	video := slices.Contains(videos, ext)
	if !filepath.IsAbs(from) || !video && !slices.Contains(pictures, ext) {
		return Item{}, ErrFile
	}
	it := Item{File: random(12) + ext, Name: strings.TrimSuffix(filepath.Base(from), filepath.Ext(from)), Video: video, Seconds: 8}
	if err := copyFile(from, filepath.Join(dir, it.File)); err != nil {
		return Item{}, ErrOpen
	}
	return it, nil
}

func copyFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	r, err := os.Open(from)
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, r)
	if e := w.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(to)
	}
	return err
}

// uses tells whether some graphic or saver has that file.
func (s *Settings) uses(file string) bool {
	has := func(items []Item) bool {
		return slices.ContainsFunc(items, func(it Item) bool { return it.File == file })
	}
	return slices.ContainsFunc(s.Graphics, func(g Graphic) bool { return has(g.media()) }) ||
		slices.ContainsFunc(s.Designs, func(g Graphic) bool { return has(g.media()) }) ||
		slices.ContainsFunc(s.Takes, func(t Take) bool { return t.Saver != nil && has(t.Saver.Items) })
}

func (s *Settings) graphic(id string) *Graphic {
	for i := range s.Graphics {
		if s.Graphics[i].ID == id {
			return &s.Graphics[i]
		}
	}
	return nil
}

// covers tells whether two lower thirds want the same place: only one is seen.
func (g *Graphic) covers(o *Graphic) bool {
	near := func(a, b float64) bool { return a-b < 15 && b-a < 15 }
	return g.ID != o.ID && g.Kind == GraphicLower && o.Kind == GraphicLower && near(g.X, o.X) && near(g.Y, o.Y)
}

// show turns one on or off. A lower third takes the place of another that was there; the one that follows the takes only
// waits until the place is free.
func (s *Settings) show(g *Graphic, on bool) {
	g.On = on
	for i := range s.Graphics {
		o := &s.Graphics[i]
		both := g.ID != o.ID && g.program() != nil && o.program() != nil // the program is in one place
		if on && (both || !g.Follow && !o.Follow && g.covers(o)) {
			o.On = false
		}
	}
}

// drawn are the graphics to be seen now, with their words. since is when each one was turned on, and aired when the take on
// air got there; on is the camera chosen in the mixer.
func (s *Settings) drawn(now, aired time.Time, on chosen, since map[string]time.Time) []Graphic {
	out := []Graphic{}
	for _, g := range s.Graphics {
		if !g.On || g.Kind == GraphicWeb {
			continue
		}
		if g.Follow {
			t := s.take(s.Program)
			if t == nil {
				continue
			}
			title, subtitle, from := t.words(on, aired)
			if title == "" || slices.ContainsFunc(s.Graphics, func(o Graphic) bool { return o.On && !o.Follow && g.covers(&o) }) {
				continue
			}
			g.Title, g.Subtitle = title, subtitle
			if x := since[g.ID]; x.After(from) {
				from = x
			}
			if g.Seconds > 0 && now.Sub(from) > time.Duration(g.Seconds)*time.Second {
				continue
			}
		}
		out = append(out, g)
	}
	return out
}
