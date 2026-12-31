package estudio

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Where two inputs go one into the other there is always one that is whole behind: nothing of what is behind both is seen.
func TestMeltLeavesNoHoles(t *testing.T) {
	const wide, high = 1920, 1080
	for layout := range boxes {
		for _, blend := range []float64{0, 5, 20, 40, mostBlend} {
			for _, size := range [][2]int{{1920, 1080}, {1280, 720}, {1440, 1080}, {1080, 1920}, {3840, 1600}} {
				at := melt(placesOf(layout), blend, float64(wide)/high)
				if layout == "corner" && !at[1].join.none() {
					t.Error("one that is over the other has no neighbours")
				}
				var seats []seat
				for _, p := range at {
					s := p.sit(size[0], size[1], wide, high)
					seats = append(seats, s)
					kx, ky := s.at[2]/float64(int32(size[0])-s.cut[0]-s.cut[2]), s.at[3]/float64(int32(size[1])-s.cut[1]-s.cut[3])
					if math.Abs(kx/ky-1) > .02 {
						t.Errorf("%s %v %v: its shape changed: %.3f %.3f", layout, blend, size, kx, ky)
					}
				}
				for range 400 {
					x, y := rand.Float64()*wide, rand.Float64()*high
					most := 0.0
					for i, s := range seats {
						b := s.at
						if x < b[0]-1 || y < b[1]-1 || x > b[0]+b[2]+1 || y > b[1]+b[3]+1 {
							continue
						}
						f, a := at[i].join.fade, 1.0
						for k, d := range []float64{x - b[0], y - b[1], b[0] + b[2] - x, b[1] + b[3] - y} {
							if w := f[k] / 100 * []float64{wide, high}[k%2]; w > 0 {
								a *= min(max(d/w, 0), 1)
							}
						}
						most = max(most, a)
					}
					if most < .99 && holes(at, seats, x, y) {
						t.Fatalf("%s %v %v: a hole at %.0f, %.0f", layout, blend, size, x, y)
					}
				}
			}
		}
	}
}

// holes says whether nobody covers a point whole.
func holes(at []Place, seats []seat, x, y float64) bool {
	rest := 1.0
	for i, s := range seats {
		b := s.at
		if x < b[0]-1 || y < b[1]-1 || x > b[0]+b[2]+1 || y > b[1]+b[3]+1 {
			continue
		}
		a := 1.0
		for k, d := range []float64{x - b[0], y - b[1], b[0] + b[2] - x, b[1] + b[3] - y} {
			if w := at[i].join.fade[k] / 100 * []float64{1920, 1080}[k%2]; w > 0 {
				a *= min(max(d/w, 0), 1)
			}
		}
		rest *= 1 - a
	}
	return rest > .02
}

// What is seen of a camera does not jump when its side begins to melt: there is more of it to show.
func TestMeltKeepsThePictureStill(t *testing.T) {
	where := func(p Place) (first, k float64) {
		s := p.sit(1920, 1080, 1920, 1080)
		k = s.drawn[0] / 1920
		return s.at[0] - float64(s.cut[0])*k, k
	}
	for i, p := range placesOf("side") {
		m := melt(placesOf("side"), 30, 16./9)[i]
		a, ka := where(p)
		b, kb := where(m)
		if math.Abs(a-b) > 1.5 || ka != kb {
			t.Errorf("%d: from %.1f by %.3f to %.1f by %.3f", i, a, ka, b, kb)
		}
	}
	// By hand, and with nothing more to show, it is made bigger.
	m := melt([]Place{{Size: 50, Y: 25}, {X: 50, Y: 25, Size: 50}}, 10, 16./9)
	if s := m[0].sit(1920, 1080, 1920, 1080); math.Abs(s.at[2]-1056) > 2 || math.Abs(s.drawn[0]-1056) > 2 {
		t.Errorf("%+v", s)
	}
}

func TestBlendAndKeyAreTidied(t *testing.T) {
	k := Take{Kind: KindMix, Layout: "side", Parts: []string{"a", "b"}, Blend: math.NaN()}
	if err := k.checkPlaces(); err != nil || k.Blend != 0 {
		t.Error(err, k.Blend)
	}
	if k.Blend = 500; k.checkPlaces() != nil || k.Blend != mostBlend {
		t.Error(k.Blend)
	}
	one := Take{Kind: KindCamera, Blend: 20, Places: []Place{{Size: 100, Key: &Key{Color: "x", Near: math.Inf(1), Smooth: -4, Spill: math.NaN()}}}}
	if err := one.checkPlaces(); err != nil || one.Blend != 0 || len(one.Places) != 1 || *one.Places[0].Key != (Key{Color: keyGreen, Near: 100}) {
		t.Errorf("%v %+v", err, one)
	}
}

// person is somebody in front of a cloth that is not lit the same everywhere.
func person(t *testing.T, cloth func(x, y int) color.RGBA) string {
	m := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	for y := range 720 {
		for x := range 1280 {
			m.SetRGBA(x, y, cloth(x, y))
			dx, dy := float64(x-640), float64(y-300)
			switch d := math.Hypot(dx, dy); {
			case d < 150:
				m.SetRGBA(x, y, color.RGBA{214, 160, 130, 255})
			case y > 430 && math.Abs(dx) < 260:
				m.SetRGBA(x, y, color.RGBA{180, 30, 40, 255})
			}
		}
	}
	p := filepath.Join(t.TempDir(), "persona.png")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, m); err != nil {
		t.Fatal(err)
	}
	return p
}

// Cameras that melt and a cloth that goes away, as the engine draws them.
func TestMeltAndKeyAreDrawn(t *testing.T) {
	s := engine(t, defaults())
	defer func() { s.Close() }()
	add := func(name, file string) string {
		k, err := s.AddTake(Take{Name: name, Kind: KindImage, File: file})
		if err != nil {
			t.Fatal(err)
		}
		return k.ID
	}
	white, red := add("blanca", paint(t, color.RGBA{220, 220, 220, 255})), add("roja", paint(t, color.RGBA{200, 30, 30, 255}))
	green := add("tela verde", person(t, func(x, y int) color.RGBA {
		return color.RGBA{uint8(20 + x/40), uint8(150 + y/12), uint8(50 + x/50), 255}
	}))
	blue := add("tela azul", person(t, func(x, y int) color.RGBA { return color.RGBA{20, uint8(60 + y/40), uint8(170 + x/30), 255} }))
	mix, err := s.AddTake(Take{Name: "las dos", Kind: KindMix, Layout: "side", Parts: []string{white, red}})
	if err != nil {
		t.Fatal(err)
	}
	type look func(x, y int) color.RGBA
	try := func(name string, parts []string, at []Place, back string, blend float64) look {
		t.Helper()
		if err := s.TryPlaces(mix.ID, parts, at, back, blend); err != nil {
			t.Fatal(err)
		}
		var m *image.RGBA
		for end := time.After(900 * time.Millisecond); ; {
			select {
			case d := <-s.pictures():
				m = d.Picture
				continue
			case <-end:
			}
			break
		}
		if m == nil {
			t.Fatalf("%s: no picture", name)
		}
		f, _ := os.Create(filepath.Join(os.Getenv("NODO_OUT"), "union-"+name+".png"))
		_ = png.Encode(f, m)
		f.Close()
		return func(x, y int) color.RGBA { return m.RGBAAt(x*lookW/100, y*lookH/100) }
	}
	near := func(what string, c, to color.RGBA, by int) {
		t.Helper()
		for _, d := range []int{int(c.R) - int(to.R), int(c.G) - int(to.G), int(c.B) - int(to.B)} {
			if d > by || d < -by {
				t.Errorf("%s: %v and not %v", what, c, to)
				return
			}
		}
	}
	w, r := color.RGBA{220, 220, 220, 255}, color.RGBA{200, 30, 30, 255}
	side, both := placesOf("side"), []string{white, red}
	p := try("corte", both, side, "", 0)
	near("a cut", p(48, 50), w, 12)
	near("a cut", p(52, 50), r, 12)
	p = try("degradado", both, side, "", 40)
	near("far from the joint", p(25, 50), w, 12)
	near("far from the joint", p(75, 50), r, 12)
	last := 255
	for x := 28; x <= 72; x += 4 { // red all along, and less and less of the rest: it never goes through black
		c := p(x, 50)
		if int(c.R) < 185 || int(c.G) > last+3 {
			t.Errorf("at %d: %v after %d", x, c, last)
		}
		last = int(c.G)
	}
	if g := p(50, 50).G; g < 60 || g > 200 {
		t.Errorf("in the middle there are both: %d", g)
	}
	try("tres", []string{green, white, red}, placesOf("three"), "", 14)
	p = try("cuatro", []string{white, red, red, white}, placesOf("four"), "", 20)
	for y := 5; y < 100; y += 10 {
		for x := 5; x < 100; x += 5 {
			if c := p(x, y); c.R < 180 {
				t.Errorf("four: at %d, %d: %v", x, y, c)
			}
		}
	}
	p = try("suave", both, []Place{{Size: 100}, {X: 25, Y: 25, Size: 50, Look: &Look{Soft: 60}}}, "", 0)
	near("the middle of a soft one", p(50, 50), r, 12)
	near("its corner", p(26, 27), w, 14)

	// What the window offers (ventana/app/src/key.rs): a cloth as it is sold, and the colour taken from the picture.
	sold, taken := Key{Near: 45, Smooth: 16, Spill: 20}, Key{Near: 30, Smooth: 16, Spill: 20}
	sky := color.RGBA{30, 90, 220, 255}
	for _, x := range []struct {
		name, id, color string
		key             Key
	}{{"verde", green, "#22b43c", taken}, {"azul", blue, "#1450c8", taken}, {"verde-vendida", green, "#00b140", sold}, {"azul-vendida", blue, "#0047bb", sold}} {
		k := x.key
		k.Color = x.color
		back, behind := "#1e5adc", sky
		if x.id == blue {
			back, behind = "#e6c81e", color.RGBA{230, 200, 30, 255}
		}
		p = try("tela-"+x.name, []string{x.id}, []Place{{Size: 100, Key: &k}}, back, 0)
		for _, q := range [][2]int{{3, 5}, {97, 5}, {20, 50}, {80, 90}, {50, 5}} {
			near("where the cloth was, "+x.name, p(q[0], q[1]), behind, 14)
		}
		near("the face, "+x.name, p(50, 40), color.RGBA{214, 160, 130, 255}, 30)
		near("the clothes, "+x.name, p(50, 90), color.RGBA{180, 30, 40, 255}, 30)
	}
	// Once it is taken away in its own scene, it is so in all the others.
	k := taken
	k.Color = "#22b43c"
	if err := s.SetPlaces(green, nil, []Place{{Size: 100, Key: &k}}, "", 0); err != nil {
		t.Fatal(err)
	}
	p = try("tela-heredada", []string{red, green}, []Place{{Size: 100}, {Size: 100}}, "", 0)
	near("the scene behind", p(5, 50), r, 14)
	near("the face", p(50, 40), color.RGBA{214, 160, 130, 255}, 30)
	p = try("tela-lados", []string{red, green}, side, "", 30)
	near("nothing of the cloth", p(95, 10), color.RGBA{}, 20)

	// What comes without background, and half seen, lets the rest be seen without any key.
	glass := add("sin fondo", person(t, func(x, _ int) color.RGBA {
		if x > 900 {
			return color.RGBA{0, 0, 100, 128} // half of a blue
		}
		return color.RGBA{}
	}))
	p = try("sin-fondo", []string{white, glass}, []Place{{Size: 100}, {Size: 100}}, "", 0)
	near("where it is empty", p(5, 50), w, 6)
	near("the face", p(50, 40), color.RGBA{214, 160, 130, 255}, 10)
	near("half seen", p(90, 20), color.RGBA{161, 161, 207, 255}, 8)
}
