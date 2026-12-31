package estudio

import (
	"image"
	"image/color"
	"math"
	"reflect"
	"testing"
	"time"
)

func TestLookIsTidied(t *testing.T) {
	if (*Look)(nil).tidy() != nil || (&Look{Colors: []string{"#ffffff"}, Motion: "run"}).tidy() != nil {
		t.Error("one that changes nothing is none")
	}
	got := (&Look{Shape: "banana", Round: 500, Edge: math.NaN(), Glow: -3, Colors: []string{"red", "#123456"}, Motion: "jump", Sides: "ends"}).tidy()
	if got == nil || !reflect.DeepEqual(*got, Look{Round: 100, Colors: []string{"#123456"}, Sides: "ends"}) {
		t.Errorf("%+v", got)
	}
	p := Place{Size: 100, Look: &Look{Shape: "circle"}}
	if p.check() != nil || p.Look == nil {
		t.Error("the circle is gone")
	}
}

func TestStylesAreRepaired(t *testing.T) {
	good := Look{Edge: 1, Colors: []string{"#ff0000"}}
	s := Settings{Styles: []Style{{Name: "no id", Look: good}, {ID: "a", Name: " uno ", Look: good}, {ID: "b", Name: "nothing in it"}, {ID: "c", Look: good}}}
	if s.repairStyles(); len(s.Styles) != 1 || s.Styles[0].Name != "uno" {
		t.Errorf("%+v", s.Styles)
	}
}

// The corners stay in the box, and with the round given back the shape touches its sides.
func TestOutline(t *testing.T) {
	for name := range figures {
		for _, b := range [][2]float64{{400, 300}, {900, 40}, {30, 500}} {
			for _, r := range []float64{0, 40, 100} {
				l := Look{Shape: name, Round: r}
				pts, round := l.outline(100, 50, b[0], b[1])
				if len(pts) > 10 || len(pts) < 3 || round < 0 {
					t.Fatalf("%q: %d corners, round %v", name, len(pts), round)
				}
				area := 0.0
				for i, p := range pts {
					q := pts[(i+1)%len(pts)]
					area += p[0]*q[1] - q[0]*p[1]
					if p[0] < 99.9 || p[0] > 100.1+b[0] || p[1] < 49.9 || p[1] > 50.1+b[1] {
						t.Errorf("%q %v round %v: a corner at %v", name, b, r, p)
					}
				}
				if area < -1 { // it turned inside out
					t.Errorf("%q %v round %v: %v", name, b, r, area)
				}
			}
		}
	}
	l := Look{Round: 100}
	if _, r := l.outline(0, 0, 400, 300); r != 150 {
		t.Errorf("a box as round as it can be: %v", r)
	}
}

// Shapes, lines and neon as they come out in what is recorded.
func TestShapesOnAir(t *testing.T) {
	set := defaults()
	set.Graphics = nil
	s := engine(t, set)
	defer func() { s.Close() }()
	white, err := s.AddTake(Take{Name: "blanca", Kind: KindImage, File: paint(t, color.RGBA{235, 235, 235, 255})})
	if err != nil {
		t.Fatal(err)
	}
	red, err := s.AddTake(Take{Name: "roja", Kind: KindImage, File: paint(t, color.RGBA{200, 30, 30, 255})})
	if err != nil {
		t.Fatal(err)
	}
	mix, err := s.AddTake(Take{Name: "formas", Kind: KindMix, Layout: "side", Parts: []string{white.ID, red.ID}})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	_ = s.Go(mix.ID, true)
	time.Sleep(300 * time.Millisecond)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	const blue = "#1f6feb"
	step := func(l Look, more ...Place) time.Duration {
		t.Helper()
		time.Sleep(400 * time.Millisecond)
		parts, at := []string{red.ID}, []Place{{X: 25, Y: 25, Size: 50, Look: &l}}
		for _, p := range more {
			parts, at = append(parts, white.ID), append(at, p)
		}
		if err := s.SetPlaces(mix.ID, parts, at, blue, 0); err != nil {
			t.Fatal(err)
		}
		time.Sleep(700 * time.Millisecond)
		return time.Since(began)
	}
	style, err := s.SaveStyle(Style{Name: "Mi neón", Look: Look{Edge: 1, Glow: 50, Colors: []string{"#ff00ff"}}})
	if err != nil || style.ID == "" {
		t.Fatal(err)
	}
	style.Name, style.Look.Colors = "El de noche", []string{"#ff00ff", "#00ffff"}
	if _, err := s.SaveStyle(style); err != nil {
		t.Error(err)
	}
	if x := s.State().Styles; len(x) != 1 || !reflect.DeepEqual(x[0], style) {
		t.Errorf("the style: %+v", x)
	}
	if _, err := s.SaveStyle(Style{ID: "gone", Name: "x", Look: style.Look}); err != ErrNotFound {
		t.Error("one that is not there was changed")
	}
	if s.DropStyle(style.ID); len(s.State().Styles) != 0 {
		t.Error("the style is still there")
	}
	circle := step(Look{Shape: "circle"})
	triangle := step(Look{Shape: "triangle"})
	round := step(Look{Round: 60})
	line := step(Look{Edge: 4, Colors: []string{"#ffffff"}})
	sides := step(Look{Edge: 4, Colors: []string{"#ffffff"}, Sides: "sides"})
	neon := step(Look{Edge: 1, Glow: 100, Colors: []string{"#00ff00"}})
	colors := step(Look{Edge: 5, Colors: []string{"#ff0000", "#00ff00", "#0000ff", "#ffff00"}})
	every := func() time.Duration {
		at, ids := []Place{}, []string{}
		for i, name := range []string{"", "circle", "triangle", "down", "diamond", "hexagon", "slant", "star"} {
			ids = append(ids, red.ID)
			at = append(at, Place{X: 1 + float64(i%4)*25, Y: 10 + float64(i/4)*45, Size: 23, Look: &Look{Shape: name, Round: 30, Edge: .5, Glow: 40, Colors: []string{"#ffff00"}}})
		}
		time.Sleep(400 * time.Millisecond)
		if err := s.SetPlaces(mix.ID, ids, at, blue, 0); err != nil {
			t.Fatal(err)
		}
		time.Sleep(700 * time.Millisecond)
		return time.Since(began)
	}()
	over := step(Look{Shape: "diamond"}, Place{X: 60, Y: 60, Size: 30, Look: &Look{Shape: "circle"}})
	step(Look{Edge: 3, Glow: 60, Colors: []string{"#ffffff"}, Motion: "run"})
	time.Sleep(1500 * time.Millisecond)
	run := time.Since(began)
	time.Sleep(500 * time.Millisecond)
	if err := s.SetPlaces(red.ID, nil, []Place{{Size: 100, Look: &Look{Shape: "circle"}}}, "#00ff00", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.Go(red.ID, true); err != nil {
		t.Fatal(err)
	}
	time.Sleep(700 * time.Millisecond)
	alone := time.Since(began)
	time.Sleep(500 * time.Millisecond)
	if x := s.State().Takes[2]; x.Back != blue || x.Places[0].Look == nil {
		t.Errorf("%+v", x)
	}
	file := s.StopRecording()
	for _, x := range []struct {
		name    string
		at      time.Duration
		x, y    float64
		r, g, b int
	}{
		{"circle", circle, .5, .5, 200, 30, 30}, {"circle", circle, .5, .27, 200, 30, 30}, {"circle", circle, .27, .5, 31, 111, 235}, {"circle", circle, .39, .3, 31, 111, 235}, {"circle", circle, .05, .05, 31, 111, 235},
		{"triangle", triangle, .5, .5, 200, 30, 30}, {"triangle", triangle, .3, .72, 200, 30, 30}, {"triangle", triangle, .3, .4, 31, 111, 235}, {"triangle", triangle, .7, .4, 31, 111, 235},
		{"round", round, .5, .27, 200, 30, 30}, {"round", round, .26, .27, 31, 111, 235}, {"round", round, .74, .73, 31, 111, 235}, {"round", round, .27, .5, 200, 30, 30},
		{"line", line, .5, .27, 255, 255, 255}, {"line", line, .26, .5, 255, 255, 255}, {"line", line, .5, .5, 200, 30, 30}, {"line", line, .23, .5, 31, 111, 235},
		{"sides", sides, .26, .5, 255, 255, 255}, {"sides", sides, .74, .5, 255, 255, 255}, {"sides", sides, .5, .27, 200, 30, 30}, {"sides", sides, .255, .26, 255, 255, 255},
		{"neon", neon, .5, .5, 200, 30, 30}, {"neon", neon, .02, .02, 31, 111, 235},
		{"colors", colors, .26, .5, 255, 0, 0}, {"colors", colors, .5, .27, 0, 255, 0}, {"colors", colors, .74, .5, 0, 0, 255}, {"colors", colors, .5, .73, 255, 255, 0},
		{"every", every, .125, .215, 200, 30, 30}, {"every", every, .375, .215, 200, 30, 30}, {"every", every, .625, .25, 200, 30, 30}, {"every", every, .875, .18, 200, 30, 30},
		{"every", every, .125, .665, 200, 30, 30}, {"every", every, .375, .665, 200, 30, 30}, {"every", every, .625, .665, 200, 30, 30}, {"every", every, .875, .665, 200, 30, 30},
		{"every", every, .55, .45, 31, 111, 235},
		{"over", over, .5, .4, 200, 30, 30}, {"over", over, .75, .75, 235, 235, 235}, {"over", over, .62, .9, 31, 111, 235},
		{"alone", alone, .5, .5, 200, 30, 30}, {"alone", alone, .1, .5, 0, 255, 0},
	} {
		if m := frame(t, file, seconds(x.at), "forma-"+x.name); !near(m, x.x, x.y, x.r, x.g, x.b) {
			t.Errorf("%s at %.2f,%.2f: %v", x.name, x.x, x.y, m.At(int(x.x*float64(m.Bounds().Dx())), int(x.y*float64(m.Bounds().Dy()))))
		}
	}
	green := func(x, y float64) int {
		m := frame(t, file, seconds(neon), "forma-neon")
		c := color.RGBAModel.Convert(m.At(int(x*float64(m.Bounds().Dx())), int(y*float64(m.Bounds().Dy())))).(color.RGBA)
		return int(c.G) - int(c.B)
	}
	if by, far := green(.24, .5), green(.10, .5); by < far+80 || far > -100 {
		t.Errorf("the light of the neon: %d beside it, %d far away", by, far)
	}
	if a, b := frame(t, file, seconds(run), "forma-corre1"), frame(t, file, seconds(run-1200*time.Millisecond), "forma-corre2"); alike(a, b) {
		t.Error("the light does not run")
	}
}

// alike says whether two pictures are the same, but for what the recording changes.
func alike(a, b image.Image) bool {
	n := 0
	for y := 0; y < a.Bounds().Dy(); y += 4 {
		for x := 0; x < a.Bounds().Dx(); x += 4 {
			p, q := color.RGBAModel.Convert(a.At(x, y)).(color.RGBA), color.RGBAModel.Convert(b.At(x, y)).(color.RGBA)
			if d := int(p.G) - int(q.G); d > 40 || d < -40 {
				n++
			}
		}
	}
	return n < 20
}

// An input with a shape is heard as the others are, alone and in a mix, once, and as loud.
func TestShapesAreHeard(t *testing.T) {
	set := defaults()
	set.Graphics = nil
	s := engine(t, set)
	defer func() { s.Close() }()
	tone, err := s.AddTake(Take{Name: "tono", Kind: KindVideo, File: clip("tono.mp4"), Loop: true, Sound: true})
	if err != nil {
		t.Fatal(err)
	}
	mix, err := s.AddTake(Take{Name: "formas", Kind: KindMix, Layout: "side", Parts: []string{tone.ID, tone.ID}})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "a picture", 5*time.Second, func() bool { return s.State().Has[tone.ID] })
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	circle := &Look{Shape: "circle", Edge: 1, Glow: 50}
	at := []float64{}
	step := func(id string, parts []string, places ...Place) {
		if err := s.SetPlaces(id, parts, places, "", 0); err != nil {
			t.Fatal(err)
		}
		if err := s.Go(id, true); err != nil {
			t.Fatal(err)
		}
		time.Sleep(900 * time.Millisecond)
		at = append(at, time.Since(began).Seconds())
		time.Sleep(900 * time.Millisecond)
	}
	step(tone.ID, nil, Place{Size: 100})
	step(tone.ID, nil, Place{Size: 100, Look: circle})
	step(mix.ID, []string{tone.ID, tone.ID}, Place{Size: 100}, Place{Size: 50, Look: circle})
	step(mix.ID, []string{tone.ID, tone.ID}, Place{Size: 100, Look: circle}, Place{Size: 50, Look: circle})
	step(mix.ID, []string{tone.ID, tone.ID}, Place{Size: 100, Look: circle, Hidden: true}, Place{Size: 50, Look: circle})
	file := s.StopRecording()
	until(t, "the recording ends", 8*time.Second, func() bool { return s.State().Recording == nil })
	plain := loud(t, file, at[0], .5)
	for i, x := range at[1:] {
		if v := loud(t, file, x, .5); v < plain-1.5 || v > plain+1.5 {
			t.Errorf("step %d: %v dB, and without a shape %v", i+1, v, plain)
		}
	}
}
