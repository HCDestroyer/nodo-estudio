package estudio

import (
	"image"
	"image/color"
	"image/png"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestCheckPlaces(t *testing.T) {
	two := []string{"a", "b"}
	for _, x := range []struct {
		name string
		t    Take
		bad  bool
		want string
	}{
		{"a layout", Take{Kind: KindMix, Layout: "side", Parts: two}, false, "side"},
		{"by hand", Take{Kind: KindMix, Layout: "side", Parts: two, Places: []Place{{Size: 100}, {X: 10, Y: 10, Size: 30}}}, false, LayoutFree},
		{"as one that comes ready", Take{Kind: KindMix, Parts: two, Places: placesOf("corner")}, false, "corner"},
		{"one input", Take{Kind: KindMix, Parts: two[:1], Places: []Place{{Size: 50}}}, false, LayoutFree},
		{"one place missing", Take{Kind: KindMix, Parts: two, Places: []Place{{Size: 100}}}, true, ""},
		{"nothing", Take{Kind: KindMix, Layout: LayoutFree}, true, ""},
		{"too many", Take{Kind: KindMix, Parts: make([]string, 13), Places: make([]Place, 13)}, true, ""},
		{"not a number", Take{Kind: KindCamera, Places: []Place{{X: math.NaN(), Size: 100}}}, true, ""},
		{"a camera in two places", Take{Kind: KindCamera, Places: []Place{{Size: 100}, {Size: 100}}}, true, ""},
		{"the waiting screen", Take{Kind: KindWait, Places: []Place{{Size: 100}}}, true, ""},
	} {
		if err := x.t.checkPlaces(); (err != nil) != x.bad || !x.bad && x.t.Layout != x.want {
			t.Errorf("%s: %v %q", x.name, err, x.t.Layout)
		}
	}
	p := Place{X: 500, Y: -500, Size: 50, Crop: [4]float64{80, -3, 80, 0}}
	if err := p.check(); err != nil || p.Crop != [4]float64{80, 0, 18, 0} || p.X != 99 || p.Y != -49 {
		t.Errorf("%v %+v", err, p)
	}
	for name, all := range boxes {
		for i, b := range all {
			if q := placesOf(name)[i]; math.Abs(q.W()-b[2])+math.Abs(q.H()-b[3]) > .001 {
				t.Errorf("%s %d: %v by %v, not %v", name, i, q.W(), q.H(), b)
			}
		}
	}
	s := Settings{Takes: []Take{{ID: "a", Kind: KindImage}, {ID: "b", Kind: KindImage}, {ID: "m", Kind: KindMix, Layout: "side", Parts: two}}}
	s.repair()
	if m := s.take("m"); m == nil || len(m.Places) != 2 {
		t.Errorf("a mix of before: %+v", m)
	}
}

// quarters is a picture with a colour in each corner: red, green, blue and yellow.
func quarters(t *testing.T) string {
	m := image.NewRGBA(image.Rect(0, 0, 640, 360))
	for y := range 360 {
		for x := range 640 {
			m.Set(x, y, [4]color.RGBA{{220, 0, 0, 255}, {0, 200, 0, 255}, {0, 0, 220, 255}, {220, 220, 0, 255}}[x/320+y/180*2])
		}
	}
	file := filepath.Join(t.TempDir(), "cuatro.png")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, m); err != nil {
		t.Fatal(err)
	}
	return file
}

// The inputs of a scene go where they are put and are cut as it is asked, also on air, and no picture is black meanwhile.
func TestInputsMove(t *testing.T) {
	set := defaults()
	set.Graphics = nil
	s := engine(t, set)
	defer func() { s.Close() }()
	four, err := s.AddTake(Take{Name: "cuatro", Kind: KindImage, File: quarters(t)})
	if err != nil {
		t.Fatal(err)
	}
	white, err := s.AddTake(Take{Name: "blanca", Kind: KindImage, File: paint(t, color.RGBA{235, 235, 235, 255})})
	if err != nil {
		t.Fatal(err)
	}
	mix, err := s.AddTake(Take{Name: "las dos", Kind: KindMix, Layout: "side", Parts: []string{white.ID, four.ID}})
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
	step := func(f func() error) time.Duration {
		t.Helper()
		time.Sleep(400 * time.Millisecond)
		if err := f(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(600 * time.Millisecond)
		return time.Since(began)
	}
	whole, half := Place{Size: 100}, Place{X: 50, Y: 50, Size: 50}
	yellow := Place{X: 10, Y: 10, Size: 80, Crop: [4]float64{50, 50, 0, 0}} // only its last quarter: 40 by 40
	first := step(func() error { return nil })
	moved := step(func() error { return s.SetPlaces(mix.ID, []string{white.ID, four.ID}, []Place{whole, half}, "", 0) })
	cut := step(func() error { return s.SetPlaces(mix.ID, []string{white.ID, four.ID}, []Place{whole, yellow}, "", 0) })
	twice := step(func() error {
		return s.SetPlaces(mix.ID, []string{white.ID, four.ID, four.ID}, []Place{whole, yellow, half}, "", 0)
	})
	hidden := half
	hidden.Hidden = true
	gone := step(func() error {
		return s.SetPlaces(mix.ID, []string{white.ID, four.ID, four.ID}, []Place{whole, yellow, hidden}, "", 0)
	})
	ready := step(func() error {
		m := mix
		m.Layout, m.Parts = "corner", []string{four.ID, white.ID}
		return s.ChangeTake(m)
	})
	// A scene of one input too: it is seen inside the mix as it was cut.
	alone := step(func() error {
		return s.SetPlaces(four.ID, nil, []Place{{Size: 200, Crop: [4]float64{0, 0, 50, 50}}}, "", 0)
	})
	again := step(func() error { return s.SetPlaces(four.ID, nil, nil, "", 0) })
	time.Sleep(500 * time.Millisecond)
	if err := s.SetPlaces(mix.ID, nil, nil, "", 0); err == nil {
		t.Error("a mix without inputs")
	}
	if st := s.State().Takes[2]; st.Layout != "corner" || len(st.Places) != 2 {
		t.Errorf("%+v", st)
	}
	file := s.State().Recording.File
	s.StopRecording()
	until(t, "the recording ends", 8*time.Second, func() bool { return s.State().Recording == nil })
	for _, x := range []struct {
		name    string
		at      time.Duration
		x, y    float64
		r, g, b int
	}{
		{"side", first, .25, .5, 235, 235, 235}, {"side", first, .6, .2, 220, 0, 0}, {"side", first, .9, .8, 220, 220, 0},
		{"moved", moved, .6, .4, 235, 235, 235}, {"moved", moved, .6, .6, 220, 0, 0}, {"moved", moved, .9, .6, 0, 200, 0}, {"moved", moved, .9, .9, 220, 220, 0},
		{"cut", cut, .12, .12, 220, 220, 0}, {"cut", cut, .48, .48, 220, 220, 0}, {"cut", cut, .53, .53, 235, 235, 235}, {"cut", cut, .07, .07, 235, 235, 235},
		{"twice", twice, .12, .12, 220, 220, 0}, {"twice", twice, .6, .9, 0, 0, 220},
		{"gone", gone, .12, .12, 220, 220, 0}, {"gone", gone, .6, .9, 235, 235, 235},
		{"ready", ready, .1, .1, 220, 0, 0}, {"ready", ready, .85, .8, 235, 235, 235},
		{"alone", alone, .1, .1, 220, 0, 0}, {"alone", alone, .6, .6, 220, 0, 0}, {"alone", alone, .85, .8, 235, 235, 235},
		{"again", again, .1, .9, 0, 0, 220}, {"again", again, .6, .1, 0, 200, 0},
	} {
		if m := frame(t, file, seconds(x.at), "mover-"+x.name); !near(m, x.x, x.y, x.r, x.g, x.b) {
			t.Errorf("%s at %.2f,%.2f: %v", x.name, x.x, x.y, m.At(int(x.x*float64(m.Bounds().Dx())), int(x.y*float64(m.Bounds().Dy()))))
		}
	}
	if n, worst := blackest(t, file); n < 150 || worst > 0 {
		t.Errorf("%d pictures, up to %d %% black", n, worst)
	}
}

// Somebody in a hurry: the inputs change many times a second on air, while they are tried too, and nothing breaks.
func TestInputsMoveInAHurry(t *testing.T) {
	set := defaults()
	set.Graphics = nil
	s := engine(t, set)
	defer func() { s.Close() }()
	go func() {
		for range s.pictures() {
		}
	}()
	var ids []string
	for _, x := range []Take{{Kind: KindImage, File: quarters(t)}, {Kind: KindVideo, File: clip("cam1.mp4"), Loop: true, Sound: true}, {Kind: KindVideo, File: clip("cam2.mp4"), Loop: true}} {
		x.Name = "x"
		k, err := s.AddTake(x)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, k.ID)
	}
	mix, err := s.AddTake(Take{Name: "mezcla", Kind: KindMix, Layout: "side", Parts: ids[:2]})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Go(mix.ID, true)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(1, 2))
	shapes := slices.Sorted(maps.Keys(figures))
	back := func() string { return []string{"", "#1f6feb", "#e5383b"}[r.IntN(3)] }
	place := func() Place {
		n := func(most int) float64 { return float64(r.IntN(most)) }
		p := Place{X: n(120) - 20, Y: n(120) - 20, Size: n(200), Crop: [4]float64{n(60), n(60), n(60), n(60)}, Hidden: r.IntN(5) == 0}
		if r.IntN(2) == 0 {
			p.Look = &Look{Shape: shapes[r.IntN(len(shapes))], Round: n(100), Edge: n(4), Glow: n(100), Colors: []string{"#12b5a6", "#e0457b", "#ffd60a"}[:r.IntN(4)], Motion: lights[r.IntN(4)], Sides: edges[r.IntN(3)]}
		}
		return p
	}
	n := 0
	for end := time.Now().Add(6 * time.Second); time.Now().Before(end); n++ {
		var parts []string
		var at []Place
		for range 1 + r.IntN(6) {
			parts, at = append(parts, ids[r.IntN(3)]), append(at, place())
		}
		one := ids[r.IntN(3)]
		var err error
		switch r.IntN(6) {
		case 0:
			err = s.SetPlaces(one, nil, at[:1], back(), 0)
		case 1:
			err = s.SetPlaces(one, nil, nil, "", 0)
		case 2:
			err = s.TryPlaces(one, nil, at[:1], "", 0)
		case 3:
			err = s.TryPlaces(mix.ID, parts, at, back(), 0)
		default:
			err = s.SetPlaces(mix.ID, parts, at, back(), 0)
		}
		if err != nil {
			t.Fatal(err)
		}
		if n%40 == 0 {
			_ = s.Go(one, r.IntN(2) == 0)
			_ = s.Go(mix.ID, r.IntN(2) == 0)
		}
		time.Sleep(time.Duration(r.IntN(12)) * time.Millisecond)
	}
	h := s.State()
	if h.Recording == nil {
		t.Fatal("the recording ended")
	}
	file := h.Recording.File
	s.StopRecording()
	until(t, "the recording ends", 8*time.Second, func() bool { return s.State().Recording == nil })
	pictures, _ := blackest(t, file)
	t.Logf("%d changes, %d pictures", n, pictures)
	if n < 200 || pictures < 150 {
		t.Errorf("%d changes, %d pictures", n, pictures)
	}
}

// What is tried is seen only in the window. An input that is there twice is heard once.
func TestTryPlaces(t *testing.T) {
	s := engine(t, defaults())
	defer func() { s.Close() }()
	four, err := s.AddTake(Take{Name: "cuatro", Kind: KindImage, File: quarters(t)})
	if err != nil {
		t.Fatal(err)
	}
	tone, err := s.AddTake(Take{Name: "tono", Kind: KindVideo, File: clip("tono.mp4"), Loop: true, Sound: true})
	if err != nil {
		t.Fatal(err)
	}
	mix, err := s.AddTake(Take{Name: "las dos", Kind: KindMix, Layout: "side", Parts: []string{tone.ID, four.ID}})
	if err != nil {
		t.Fatal(err)
	}
	seen := func(what string, x, y int, r, g, b int) {
		t.Helper()
		for end := time.After(5 * time.Second); ; {
			select {
			case d := <-s.pictures():
				c := d.Picture.RGBAAt(x*lookW/100, y*lookH/100)
				if far := func(a uint8, b int) bool { return int(a)-b > 25 || b-int(a) > 25 }; !far(c.R, r) && !far(c.G, g) && !far(c.B, b) {
					return
				}
			case <-end:
				t.Fatalf("%s was not seen", what)
			}
		}
	}
	if err := s.TryPlaces(four.ID, nil, nil, "", 0); err != nil {
		t.Fatal(err)
	}
	seen("the picture whole", 90, 90, 220, 220, 0)
	if err := s.TryPlaces(four.ID, nil, []Place{{Size: 200, Crop: [4]float64{50, 0, 0, 50}}}, "", 0); err != nil {
		t.Fatal(err)
	}
	seen("the picture cut", 90, 90, 0, 200, 0)
	if err := s.TryPlaces(mix.ID, []string{four.ID}, []Place{{Size: 100}}, "", 0); err != nil {
		t.Fatal(err)
	}
	seen("another scene", 10, 90, 0, 0, 220)
	if err := s.TryPlaces(mix.ID, nil, nil, "", 0); err != nil {
		t.Fatal(err)
	}
	seen("nothing", 10, 90, 0, 0, 0)
	if err := s.TryPlaces(NewMix, []string{four.ID}, []Place{{X: 50, Size: 50}}, "", 0); err != nil {
		t.Fatal(err)
	}
	seen("one that is not made yet", 95, 10, 0, 200, 0)
	if m := s.State().Takes[2]; m.Layout != "side" {
		t.Errorf("it changed: %+v", m)
	}
	if err := s.RemoveTake(mix.ID); err != nil { // while it is being looked at
		t.Fatal(err)
	}
	if err := s.TryPlaces("", nil, nil, "", 0); err != nil {
		t.Fatal(err)
	}
	mix, err = s.AddTake(Take{Name: "sonido", Kind: KindMix, Parts: []string{tone.ID, tone.ID}, Places: []Place{{Size: 50}, {X: 50, Size: 50}}})
	if err != nil {
		t.Fatal(err)
	}
	heard := func(id string) float64 {
		_ = s.Go(id, true)
		time.Sleep(500 * time.Millisecond)
		if err := s.StartRecording(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(1500 * time.Millisecond)
		file := s.State().Recording.File
		s.StopRecording()
		until(t, "the recording ends", 8*time.Second, func() bool { return s.State().Recording == nil })
		return loud(t, file, .3, .9)
	}
	one, two := heard(tone.ID), heard(mix.ID)
	if one < -40 || math.Abs(one-two) > 1 {
		t.Errorf("alone %.1f dB, twice in a scene %.1f dB", one, two)
	}
}
