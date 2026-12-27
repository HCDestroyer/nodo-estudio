//go:build windows

package estudio

import (
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// cell is the small picture of a take.
func (s *Studio) cell(id string) *image.RGBA {
	m := s.glance()
	for i, k := range s.State().Takes {
		if k.ID == id && m != nil {
			at := image.Pt(i%4*320, i/4*180)
			return m.SubImage(image.Rectangle{Min: at, Max: at.Add(image.Pt(320, 180))}).(*image.RGBA)
		}
	}
	return nil
}

// moved says how many of its dots are different, of each thousand.
func moved(a, b *image.RGBA) int {
	if a == nil || b == nil {
		return 0
	}
	n, all := 0, 0
	for y := range 180 {
		for x := range 320 {
			p, q := a.RGBAAt(a.Rect.Min.X+x, a.Rect.Min.Y+y), b.RGBAAt(b.Rect.Min.X+x, b.Rect.Min.Y+y)
			d := func(u, v uint8) int { return max(int(u)-int(v), int(v)-int(u)) }
			all++
			if d(p.R, q.R)+d(p.G, q.G)+d(p.B, q.B) > 6 {
				n++
			}
		}
	}
	return n * 1000 / all
}

func (s *Studio) shows(id string, r, g, b int) bool {
	m := s.cell(id)
	if m == nil {
		return false
	}
	c := m.RGBAAt(m.Rect.Min.X+160, m.Rect.Min.Y+30)
	ok := func(v uint8, w int) bool { return int(v)-w < 50 && w-int(v) < 50 }
	return ok(c.R, r) && ok(c.G, g) && ok(c.B, b)
}

func TestSaversMove(t *testing.T) {
	s := engine(t, defaults())
	files, err := s.AddMedia([]string{paint(t, color.RGBA{255, 0, 0, 255}), paint(t, color.RGBA{0, 0, 255, 255})})
	if err != nil {
		t.Fatal(err)
	}
	files[0].Seconds, files[1].Seconds = 2, 2
	for _, bad := range []*Saver{nil, {Style: "x"}, {Style: "photos"}, {Style: "photos", Items: []Item{{File: "../estudio.json"}}}, {Style: "photos", Items: []Item{{File: "no.png"}}}} {
		if _, err := s.AddTake(Take{Name: "x", Kind: KindSaver, Saver: bad}); err == nil {
			t.Errorf("%+v was taken", bad)
		}
	}
	ids := map[string]string{}
	for _, style := range savers {
		v := &Saver{Style: style, Text: "Volvemos", Color: "#ff7a1a", Clock: true}
		if style == "photos" {
			v.Items = files
		}
		k, err := s.AddTake(Take{Name: style, Kind: KindSaver, Saver: v})
		if err != nil {
			t.Fatal(err)
		}
		ids[style] = k.ID
	}
	for _, style := range savers {
		var first *image.RGBA
		until(t, style+" moves", 15*time.Second, func() bool {
			m := s.cell(ids[style])
			if first == nil || moved(first, m) == 0 {
				first = m
				time.Sleep(300 * time.Millisecond)
				return false
			}
			return true
		})
	}
	red, blue := func() bool { return s.shows(ids["photos"], 255, 0, 0) }, func() bool { return s.shows(ids["photos"], 0, 0, 255) }
	until(t, "the first picture", 6*time.Second, red)
	until(t, "the second", 6*time.Second, blue)
	until(t, "and the first again", 6*time.Second, red)
	snap(t, s, "salvapantallas")

	// It changes on air without starting again, and the files nobody uses any more go away.
	if err := s.Go(ids["photos"], true); err != nil {
		t.Fatal(err)
	}
	k := *s.set.take(ids["photos"])
	k.Saver = &Saver{Style: "photos", Items: files[1:], Color: "#ffffff"}
	if err := s.ChangeTake(k); err != nil {
		t.Fatal(err)
	}
	until(t, "the new one", 6*time.Second, blue)
	there := func(it Item) bool { _, err := os.Stat(filepath.Join(s.graphicsDir(), it.File)); return err == nil }
	until(t, "the file that is not used goes", 6*time.Second, func() bool { return !there(files[0]) })
	if !there(files[1]) {
		t.Error("a file that is used was deleted")
	}
	_ = s.Go("wait", true)
	time.Sleep(700 * time.Millisecond)
	if err := s.RemoveTake(ids["photos"]); err != nil {
		t.Fatal(err)
	}
	until(t, "its files go with it", 8*time.Second, func() bool { return !there(files[1]) })
}

// A window is seen, heard when it is asked for, and comes back when its program is opened again.
func TestWindowIsATake(t *testing.T) {
	s := engine(t, defaults())
	open := func() *exec.Cmd {
		c := exec.Command("ffplay", "-v", "error", "-window_title", "Nodo prueba de ventana", "-volume", "2", "-loop", "0", "-x", "480", "-y", "270", "-left", "0", "-top", "0", clip("tono.mp4"))
		if err := c.Start(); err != nil {
			t.Skip("no ffplay")
		}
		t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
		return c
	}
	p := open()
	device := ""
	until(t, "the window is in the list", 6*time.Second, func() bool {
		for _, w := range s.Devices().Windows {
			if strings.Contains(w.Name, "Nodo prueba de ventana") {
				device = w.ID
			}
		}
		return device != ""
	})
	k, err := s.AddTake(Take{Name: "ventana", Kind: KindWindow, Device: device})
	if err != nil {
		t.Fatal(err)
	}
	has := func() bool { return s.State().Has[k.ID] }
	until(t, "it is seen", 6*time.Second, has)
	k.Sound = true
	if err := s.ChangeTake(k); err != nil {
		t.Fatal(err)
	}
	until(t, "it is heard", 6*time.Second, func() bool { return s.Levels()[k.ID] > -90 && s.Levels()[k.ID] != 0 })
	t.Logf("level %v", s.Levels()[k.ID])
	until(t, "still seen", 3*time.Second, has)
	_ = p.Process.Kill()
	until(t, "it is noticed that it was closed", 6*time.Second, func() bool { return !has() })
	open()
	until(t, "it comes back", 8*time.Second, has)
	until(t, "with its sound", 9*time.Second, func() bool { return s.Levels()[k.ID] > -90 && s.Levels()[k.ID] != 0 })
}

// A video that repeats keeps going; one that does not stops at its last picture, and starts again when it goes on air.
func TestVideoRepeats(t *testing.T) {
	short := filepath.Join(t.TempDir(), "corto.mp4")
	if b, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=640x360:rate=30", "-t", "2", "-pix_fmt", "yuv420p", short).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	s := engine(t, defaults())
	defer s.Close()
	k, err := s.AddTake(Take{Name: "corto", Kind: KindVideo, File: short, Loop: true})
	if err != nil {
		t.Fatal(err)
	}
	moving := func() bool { // a busy computer gets a small picture each half second, or later
		a := s.cell(k.ID)
		for range 15 {
			time.Sleep(100 * time.Millisecond)
			if moved(a, s.cell(k.ID)) > 0 {
				return true
			}
		}
		return false
	}
	until(t, "it plays", 5*time.Second, moving)
	time.Sleep(5 * time.Second) // opening it may take a while in a busy computer
	clock := func() int64 { return s.open[k.ID].src.Time() }
	was, since, still := clock(), time.Now(), time.Duration(0) // the clip's own clock, also when it starts over
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if now := clock(); now != was {
			still, was, since = max(still, time.Since(since)), now, time.Now()
		}
	}
	if still = max(still, time.Since(since)); still > 600*time.Millisecond {
		t.Errorf("the clip stopped for %v", still)
	}
	t.Logf("the clip was never still for more than %v", still)
	for range 6 {
		if !moving() {
			t.Error("its picture stopped")
		}
	}
	k.Loop = false
	if err := s.ChangeTake(k); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	if moving() || !s.State().Has[k.ID] {
		t.Error("it does not stay in its last picture")
	}
	_ = s.Go(k.ID, true)
	until(t, "it starts again on air", 3*time.Second, moving)
	time.Sleep(3 * time.Second)
	if moving() {
		t.Error("it goes on")
	}
	k.Loop = true
	if err := s.ChangeTake(k); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	until(t, "it repeats again", 3*time.Second, moving)
}
