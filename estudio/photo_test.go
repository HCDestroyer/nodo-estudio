package estudio

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// photograph is one of 40 by 20 whose left half is red, held in one of the eight ways.
func photograph(t *testing.T, name string, turn byte) string {
	t.Helper()
	m := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for i := range 800 {
		c := color.RGBA{0, 0, 220, 255}
		if i%40 < 20 {
			c = color.RGBA{220, 0, 0, 255}
		}
		m.Set(i%40, i/40, c)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, m, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	exif := append([]byte("\xff\xe1\x00\x22Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00"), turn, 0, 0, 0, 0, 0, 0, 0)
	file := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(file, slices.Concat(b.Bytes()[:2], exif, b.Bytes()[2:]), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestPhotographsStandUp(t *testing.T) {
	p := &photos{dir: filepath.Join(t.TempDir(), "fotos")}
	for turn, want := range map[byte]struct {
		w, h, x, y int // its size, and a point that is red
	}{1: {40, 20, 5, 10}, 3: {40, 20, 35, 10}, 6: {20, 40, 10, 5}, 8: {20, 40, 10, 35}} {
		file := photograph(t, "foto.jpg", turn)
		before, _ := os.ReadFile(file)
		got := p.open(file)
		if (got == file) != (turn == 1) {
			t.Fatalf("%d opens %s", turn, got)
		}
		f, err := os.Open(got)
		if err != nil {
			t.Fatal(err)
		}
		m, err := jpeg.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if r, _, b, _ := m.At(want.x, want.y).RGBA(); m.Bounds().Dx() != want.w || m.Bounds().Dy() != want.h || r < 3*b {
			t.Errorf("%d: %v, %d of red and %d of blue", turn, m.Bounds(), r>>8, b>>8)
		}
		if after, _ := os.ReadFile(file); !bytes.Equal(before, after) {
			t.Error("the photograph of the person changed")
		}
		if again := p.open(file); again != got {
			t.Errorf("it is made again: %s", again)
		}
	}
}

func TestPhotographsAreMadeApart(t *testing.T) {
	p := &photos{dir: filepath.Join(t.TempDir(), "fotos")}
	good := photograph(t, "foto.jpg", 6)
	bad := photograph(t, "rota.jpg", 6)
	b, _ := os.ReadFile(bad)
	_ = os.WriteFile(bad, b[:60], 0o600)
	if p.soon(good) || p.soon(bad) {
		t.Error("it did not have to be made")
	}
	for _, f := range []string{good, bad} { // one that cannot be made does not stop the channel
		until(t, f, 5*time.Second, func() bool { return p.soon(f) })
	}
	if got := p.open(bad); got != bad {
		t.Errorf("a broken one opens %s", got)
	}
	if !p.soon(filepath.Join(p.dir, "no.jpg")) {
		t.Error("one that is not there is waited for")
	}
	made, _ := p.ready(good)
	old := time.Now().Add(-2 * photoStays)
	_ = os.Chtimes(made, old, old)
	p.tidy()
	if left, _ := filepath.Glob(filepath.Join(p.dir, "*")); len(left) != 0 {
		t.Errorf("still there: %v", left)
	}
}
