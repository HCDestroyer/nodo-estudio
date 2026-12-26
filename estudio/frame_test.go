//go:build windows

package estudio

import (
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestCheckDesign(t *testing.T) {
	dir := t.TempDir()
	good := Graphic{Name: "L", Kind: GraphicCanvas, Layers: []Layer{{Kind: LayerBox, W: 100, H: 100}, {Kind: LayerProgram, X: 60, Y: 60, W: 300, H: 78}, {ID: "a", Kind: LayerText, Text: " hola "}, {ID: "a", Kind: LayerQR, X: -500}}}
	if err := good.check(dir); err != nil {
		t.Fatal(err)
	}
	p := good.program()
	if p == nil || p.W != 100 || p.X != 0 || p.Y != 22 || good.Layers[2].Text != "hola" || good.Layers[3].ID == "a" || good.Layers[3].X < -1 || good.Layers[0].ID == "" {
		t.Errorf("%+v", good.Layers)
	}
	for name, l := range map[string][]Layer{"empty": {}, "two programs": {{Kind: LayerProgram}, {Kind: LayerProgram}}, "unknown": {{Kind: "x"}}, "a file elsewhere": {{Kind: LayerMedia, Items: []Item{{File: `..\x.png`}}}}, "a file that is not there": {{Kind: LayerMedia, Items: []Item{{File: "x.png"}}}}} {
		g := Graphic{Name: "x", Kind: GraphicCanvas, Layers: l}
		if g.check(dir) == nil {
			t.Errorf("%s passes", name)
		}
	}
	every, at := Graphic{Kind: GraphicCanvas, EveryMin: 5, Seconds: 30}, time.Unix(1000, 0)
	for s, want := range map[int]bool{0: true, 29: true, 31: false, 329: false, 331: true, 361: false} {
		if every.turn(at.Add(time.Duration(s)*time.Second), at) != want {
			t.Errorf("at %d s: %v", s, !want)
		}
	}
	s := Settings{Graphics: []Graphic{good, good}}
	s.Graphics[0].ID, s.Graphics[1].ID = "1", "2"
	s.show(&s.Graphics[0], true)
	s.show(&s.Graphics[1], true)
	if s.Graphics[0].On || !s.Graphics[1].On {
		t.Error("the program is in two places")
	}
}

// blackest looks at every point of every picture of a recording: how many pictures, and the largest share that is black.
func blackest(t *testing.T, file string) (pictures, worst int) {
	b, err := exec.Command("ffmpeg", "-hide_banner", "-i", file, "-vf", "blackframe=amount=0:threshold=30", "-an", "-f", "null", "-").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`pblack:(\d+)`).FindAllSubmatch(b, -1) {
		v, _ := strconv.Atoi(string(m[1]))
		pictures, worst = pictures+1, max(worst, v)
	}
	return pictures, worst
}

// The program shrinks into a design, with what the design has around it and over it, and comes back whole. No picture is black.
func TestTheProgramShrinks(t *testing.T) {
	set := defaults()
	set.Graphics = nil
	s := engine(t, set)
	defer func() { s.Close() }()
	red, err := s.AddTake(Take{Name: "roja", Kind: KindImage, File: paint(t, color.RGBA{220, 0, 0, 255})})
	if err != nil {
		t.Fatal(err)
	}
	yellow, err := s.AddTake(Take{Name: "amarilla", Kind: KindImage, File: paint(t, color.RGBA{220, 220, 0, 255})})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Go(red.ID, true)
	art, err := s.AddMedia([]string{paint(t, color.RGBA{0, 160, 220, 255})})
	if err != nil {
		t.Fatal(err)
	}
	g, err := s.AddGraphic(Graphic{Name: "L", Kind: GraphicCanvas, Motion: "fade", Layers: []Layer{
		{Kind: LayerBox, W: 100, H: 100, Opacity: 100, Color: "#00c800"},
		{Kind: LayerMedia, X: 80, W: 20, H: 80, Opacity: 100, Fit: "cover", Items: art},
		{Kind: LayerProgram, W: 80, H: 80, Opacity: 100},
		{Kind: LayerBox, X: 30, Y: 30, W: 10, H: 10, Opacity: 100, Color: "#ffffff"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "the graphics", 30*time.Second, s.isDrawn)
	time.Sleep(time.Second)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	in := func() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.frame.in }
	time.Sleep(time.Second)
	_ = s.ShowGraphic(g.ID, true)
	asked := time.Now()
	until(t, "it shrinks", 10*time.Second, in)
	t.Logf("it begins %.2f s after it is asked", time.Since(asked).Seconds())
	time.Sleep(1500 * time.Millisecond)
	small := time.Since(began)
	time.Sleep(500 * time.Millisecond)
	_ = s.Go(yellow.ID, false) // the cameras go on changing inside
	time.Sleep(1200 * time.Millisecond)
	other := time.Since(began)
	time.Sleep(400 * time.Millisecond)
	if err := s.KeepDesign(g); err != nil {
		t.Error(err)
	}
	_ = s.ShowGraphic(g.ID, false)
	time.Sleep(1500 * time.Millisecond)
	whole := time.Since(began)
	time.Sleep(500 * time.Millisecond)
	file := s.State().Recording.File
	s.StopRecording()
	until(t, "the recording ends", 8*time.Second, func() bool { return s.State().Recording == nil })
	until(t, "the page under is closed", 6*time.Second, func() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.frame.src == 0 })
	for _, x := range []struct {
		name    string
		at      time.Duration
		x, y    float64
		r, g, b int
	}{
		{"small", small, 0.1, 0.1, 220, 0, 0}, {"small", small, 0.77, 0.77, 220, 0, 0}, {"small", small, 0.9, 0.4, 0, 160, 220}, {"small", small, 0.5, 0.9, 0, 200, 0}, {"small", small, 0.9, 0.9, 0, 200, 0}, {"small", small, 0.35, 0.35, 255, 255, 255},
		{"other", other, 0.1, 0.1, 220, 220, 0}, {"other", other, 0.9, 0.4, 0, 160, 220},
		{"whole", whole, 0.9, 0.9, 220, 220, 0}, {"whole", whole, 0.35, 0.35, 220, 220, 0},
	} {
		if m := frame(t, file, seconds(x.at), "lienzo-"+x.name); !near(m, x.x, x.y, x.r, x.g, x.b) {
			t.Errorf("%s at %.2f,%.2f: %v", x.name, x.x, x.y, m.At(int(x.x*float64(m.Bounds().Dx())), int(x.y*float64(m.Bounds().Dy()))))
		}
	}
	if n, worst := blackest(t, file); n < 150 || worst > 0 {
		t.Errorf("%d pictures, up to %d %% black", n, worst)
	}
	// A design that was kept has its files when the graphic goes.
	if err := s.RemoveGraphic(g.ID); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	d := s.State().Designs
	if len(d) != 1 || d[0].On {
		t.Fatalf("%+v", d)
	}
	if _, err := os.Stat(filepath.Join(s.graphicsDir(), art[0].File)); err != nil {
		t.Error(err)
	}
	if _, err := s.AddGraphic(d[0]); err != nil {
		t.Error(err)
	}
	if err := s.DropDesign(d[0].ID); err != nil || len(s.State().Designs) != 0 {
		t.Error(err)
	}
	if !slices.ContainsFunc(s.State().Graphics, func(g Graphic) bool { return g.Kind == GraphicCanvas }) {
		t.Error("the copy went too")
	}
}
