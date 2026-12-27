package mixer_test

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"nodo/estudio/mixer"
	"nodo/estudio/mixer/sim"
)

func save(t *testing.T, w, h int, at func(x, y int) color.Color) string {
	p := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			p.Set(x, y, at(x, y))
		}
	}
	file := filepath.Join(t.TempDir(), "p.png")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, p); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestAPictureGoesWhereItIsAsked(t *testing.T) {
	red := func(int, int) color.Color { return color.NRGBA{255, 0, 0, 255} }
	logo, screen, upright := save(t, 400, 200, red), save(t, 1920, 1080, red), save(t, 300, 900, red)
	for _, c := range []struct {
		file, where string
		size        int
		want        image.Rectangle
	}{
		{screen, mixer.WhereFull, 0, image.Rect(0, 0, 1920, 1080)},
		{logo, mixer.WhereFull, 0, image.Rect(0, 60, 1920, 1020)},
		{upright, mixer.WhereFull, 0, image.Rect(780, 0, 1140, 1080)},
		{logo, mixer.WhereTopRight, 20, image.Rect(1476, 60, 1860, 252)},
		{logo, mixer.WhereBottomLeft, 20, image.Rect(60, 828, 444, 1020)},
		{logo, mixer.WhereCenter, 50, image.Rect(480, 300, 1440, 780)},
		{upright, mixer.WhereBottomRight, 100, image.Rect(1540, 60, 1860, 1020)},
	} {
		p, err := mixer.Picture(c.file, c.where, c.size)
		if err != nil {
			t.Fatal(err)
		}
		in, out := c.want.Min, c.want.Max
		covers := func(x, y int) bool { return p.RGBAAt(x, y).A > 128 }
		if !covers(in.X+1, in.Y+1) || !covers(out.X-2, out.Y-2) || in.X > 2 && covers(in.X-2, in.Y+5) || in.Y > 2 && covers(in.X+5, in.Y-2) || out.X < 1918 && covers(out.X+2, out.Y-5) || out.Y < 1078 && covers(out.X-5, out.Y+2) {
			t.Errorf("%s %d: it is not in %v", c.where, c.size, c.want)
		}
	}
	if _, err := mixer.Picture(os.Args[0], "", 0); err != mixer.ErrPicture {
		t.Errorf("a program is no picture: %v", err)
	}
}

// A picture arrives whole, also when packets get lost, and goes over the cameras.
func TestThePicturesOfTheMixer(t *testing.T) {
	noise := rand.New(rand.NewPCG(1, 2))
	// Something that cannot be shortened, some of one colour, and nothing.
	file := save(t, 1920, 1080, func(x, y int) color.Color {
		switch {
		case y < 60:
			return color.NRGBA{uint8(noise.Uint32()), uint8(x), uint8(y), 255}
		case y < 540:
			return color.NRGBA{255, 0, 0, 255}
		}
		return color.NRGBA{255, 255, 255, 0}
	})
	for _, lose := range []int{0, 25} {
		m, err := sim.Start("127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		m.Lose = lose
		d := open(t, m.Addr())
		d.until(t, "its store", func(s mixer.State) bool { return s.Stills.Room == sim.Room && s.Stills.Sending == -1 })
		d.orders <- mixer.Order{Do: mixer.Load, File: "none.png", Name: "x", Where: mixer.WhereFull}
		d.until(t, "it says that it could not", func(s mixer.State) bool { return s.Stills.Failed && len(s.Stills.Kept) == 0 })
		for n, name := range []string{"Logo del canal", "Otra"} {
			d.orders <- mixer.Order{Do: mixer.Load, File: file, Name: name, Where: mixer.WhereFull}
			d.until(t, "the picture", func(s mixer.State) bool {
				return !s.Stills.Failed && s.Stills.Sending == -1 && len(s.Stills.Kept) == n+1 && s.Stills.Kept[n] == mixer.Kept{N: n, Name: name}
			})
			d.until(t, "it is the next one", func(s mixer.State) bool { return s.Stills.Chosen == n })
		}
		b := m.Points(0)
		if len(b) != 1920*1080*4 {
			t.Fatalf("%d bytes arrived", len(b))
		}
		at := func(x, y int) (cover, colour, light uint32) {
			v := binary.BigEndian.Uint32(b[(y*1920+x)*4:])
			return v >> 20, v >> 10 & 1023, v & 1023
		}
		// Red of television: light 250, less blue than none (409) and all the red (960).
		if a, cb, y := at(800, 300); a != 940 || cb != 409 || y != 250 {
			t.Errorf("red: %d %d %d", a, cb, y)
		}
		if _, cr, _ := at(801, 300); cr != 960 {
			t.Errorf("red: %d", cr)
		}
		if a, c, y := at(800, 900); a != 64 || c != 512 || y != 64 {
			t.Errorf("nothing: %d %d %d", a, c, y)
		}
		d.orders <- mixer.Order{Do: mixer.Over, On: true}
		d.orders <- mixer.Order{Do: mixer.Over, On: true} // twice is once
		d.until(t, "over the cameras", func(s mixer.State) bool { return s.Stills.Over })
		d.orders <- mixer.Order{Do: mixer.Drop, Input: 0}
		d.until(t, "one less", func(s mixer.State) bool { return len(s.Stills.Kept) == 1 && s.Stills.Kept[0].N == 1 && s.Stills.Over })
		d.stop()
		m.Close()
	}
}
