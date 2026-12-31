package estudio

import (
	"encoding/json"
	"image"
	"image/color"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// moving makes a red square that goes to the right over nothing, in the ways that the editing programs write it.
func moving(t *testing.T) map[string]string {
	t.Helper()
	dir := t.TempDir()
	at := func(n string) string { return filepath.Join(dir, n) }
	run := func(args ...string) {
		if b, err := exec.Command("ffmpeg", append([]string{"-v", "error", "-y"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
	}
	in := "between(X,40+T*60,200+T*60)*between(Y,100,260)*255"
	run("-f", "lavfi", "-i", "color=black:s=640x360:r=30:d=3,format=rgba,geq=r='"+in+"':g=0:b=0:a='"+in+"'", "-c:v", "qtrle", at("animation.mov"))
	for name, args := range map[string][]string{
		"prores.mov": {"-c:v", "prores_ks", "-profile:v", "4444", "-pix_fmt", "yuva444p10le"},
		"png.mov":    {"-c:v", "png"},
		"vp9.webm":   {"-c:v", "libvpx-vp9", "-pix_fmt", "yuva420p"},
		"vp8.webm":   {"-c:v", "libvpx", "-pix_fmt", "yuva420p", "-auto-alt-ref", "0"},
		"apng.png":   {"-f", "apng", "-plays", "0"},
		"anim.webp":  {"-c:v", "libwebp_anim", "-lossless", "1", "-loop", "0"},
		"anim.gif":   {"-vf", "split[a][b];[a]palettegen=reserve_transparent=1[p];[b][p]paletteuse"},
	} {
		run(append(append([]string{"-i", at("animation.mov")}, args...), at(name))...)
	}
	out := map[string]string{}
	for _, f := range []string{"animation.mov", "prores.mov", "png.mov", "vp9.webm", "vp8.webm", "apng.png", "anim.webp", "anim.gif"} {
		out[f] = at(f)
	}
	return out
}

// square is where the red begins, in parts of a hundred of the picture, over the green; -1 when what is seen is something else.
func square(m image.Image) int {
	if !near(m, .98, .98, 0, 255, 0) || !near(m, .02, .02, 0, 255, 0) || !near(m, .02, .5, 0, 255, 0) {
		return -1
	}
	for x := range 100 {
		if near(m, float64(x)/100, .5, 255, 0, 0) {
			return x
		}
	}
	return -1
}

// looks are what has to be seen in a recording, and when.
type looks struct {
	t     *testing.T
	s     *Studio
	began time.Time
	all   []lookAt
}

type lookAt struct {
	what string
	at   [2]time.Duration
}

// overGreen leaves a green scene on air, that is being recorded.
func overGreen(t *testing.T, s *Studio) (green string, l *looks) {
	t.Helper()
	k, err := s.AddTake(Take{Name: "verde", Kind: KindImage, File: paint(t, color.RGBA{0, 255, 0, 255})})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "the page of the graphics", 25*time.Second, s.isDrawn)
	_ = s.Go(k.ID, true)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	return k.ID, &looks{t: t, s: s, began: time.Now()}
}

func (l *looks) add(what string) {
	x := lookAt{what: what}
	time.Sleep(time.Second)
	x.at[0] = time.Since(l.began)
	time.Sleep(500 * time.Millisecond)
	x.at[1] = time.Since(l.began)
	time.Sleep(200 * time.Millisecond)
	l.all = append(l.all, x)
}

// check looks that the red goes to the right over the green, each time.
func (l *looks) check() {
	l.t.Helper()
	file := l.s.StopRecording()
	for _, x := range l.all {
		name := "sin-fondo-" + strings.ReplaceAll(x.what, " ", "-")
		a, b := square(frame(l.t, file, seconds(x.at[0]), name+"-1")), square(frame(l.t, file, seconds(x.at[1]), name+"-2"))
		if a < 0 || b < 0 || a == b {
			l.t.Errorf("%s: %d, then %d", x.what, a, b)
		}
	}
}

// What an animation leaves empty lets the rest be seen, whatever program made it: as an input of a scene.
func TestAnAnimationWithoutBackgroundInAScene(t *testing.T) {
	files := moving(t)
	s := engine(t, defaults())
	defer s.Close()
	green, l := overGreen(t, s)
	for _, n := range slices.Sorted(maps.Keys(files)) {
		kind := KindVideo
		if slices.Contains(stays, filepath.Ext(n)) {
			kind = KindImage
		}
		a, err := s.AddTake(Take{Name: n, Kind: kind, File: files[n], Loop: true})
		if n == "anim.webp" { // the engine does not know them: it is said, and not left black
			if err != ErrMoving {
				t.Errorf("%s: %v", n, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", n, err)
			continue
		}
		mix, err := s.AddTake(Take{Name: "mezcla", Kind: KindMix, Layout: LayoutFree, Parts: []string{green, a.ID}, Places: []Place{{Size: 100}, {Size: 100}}})
		if err != nil {
			t.Fatal(err)
		}
		_ = s.Go(mix.ID, true)
		l.add("scene " + n)
		_ = s.Go(green, true)
		_ = s.RemoveTake(a.ID)
	}
	l.check()
}

// The same over the picture, among the graphics.
func TestAnAnimationWithoutBackgroundOverThePicture(t *testing.T) {
	files := moving(t)
	s := engine(t, defaults())
	defer s.Close()
	_, l := overGreen(t, s)
	for _, n := range slices.Sorted(maps.Keys(files)) {
		items, err := s.AddMedia([]string{files[n]})
		if err != nil {
			t.Errorf("%s: %v", n, err)
			continue
		}
		kind := GraphicAds
		if n == "animation.mov" || n == "apng.png" {
			kind = GraphicLogo
		}
		g, err := s.AddGraphic(Graphic{Name: n, Kind: kind, Items: items, X: 50, Y: 50, Size: 100, Motion: "none"})
		if err != nil {
			t.Errorf("%s: %v", n, err)
			continue
		}
		_ = s.ShowGraphic(g.ID, true)
		l.add("graphic " + n)
		_ = s.RemoveGraphic(g.ID)
	}
	l.check()
}

// An animation begins with nothing: in the small pictures it is seen by its middle.
func TestAnAnimationInTheSmallPictures(t *testing.T) {
	s := engine(t, defaults())
	defer s.Close()
	from := filepath.Join(t.TempDir(), "tarde.mov")
	if b, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=black:s=640x360:r=30:d=3,format=rgba,geq=r=255:g=0:b=0:a='if(between(T,1,2),255,0)'", "-c:v", "qtrle", from).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	items, err := s.AddMedia([]string{from})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "the page of the graphics", 25*time.Second, s.isDrawn)
	for i, kind := range []string{GraphicLogo, GraphicAds} {
		b, _ := json.Marshal([]Graphic{{ID: "a", Kind: kind, Items: items, X: 50, Y: 50, Size: 100, Motion: "none", Color: "#ffffff"}})
		if err := s.SetDraft(Draft{N: i + 1, Way: "still", Cells: b}); err != nil {
			t.Fatal(err)
		}
		for end := time.After(20 * time.Second); ; {
			var d Drawn
			select {
			case d = <-s.pictures():
			case <-end:
				t.Fatalf("%s: it is not drawn", kind)
			}
			if d.N == i+1 {
				if c := d.Picture.RGBAAt(lookW/2, lookH/2); c.R < 200 || c.A < 200 {
					t.Errorf("%s: %v", kind, c)
				}
				break
			}
		}
	}
}

// One that takes long says how far it is, can be left, and leaves nothing behind.
func TestAnAnimationIsLeft(t *testing.T) {
	s := engine(t, defaults())
	defer s.Close()
	from := filepath.Join(t.TempDir(), "larga.mov")
	if b, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc2=s=1920x1080:r=30:d=15,format=rgba", "-c:v", "qtrle", from).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	type end struct {
		items []Item
		err   error
	}
	ends := make(chan end, 2)
	for range 2 { // the second one waits for its turn
		go func() { i, err := s.AddMedia([]string{from}); ends <- end{i, err} }()
	}
	until(t, "it says how far it is", 15*time.Second, func() bool {
		m := s.State().Making
		return m != nil && m.Name == "larga" && m.Percent > 2
	})
	for range 2 {
		until(t, "it is being made", 5*time.Second, func() bool { return s.State().Making != nil })
		s.StopMaking()
		select {
		case e := <-ends:
			if e.err != ErrStopped || len(e.items) != 0 {
				t.Errorf("%v %v", e.items, e.err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("it goes on")
		}
	}
	if m := s.State().Making; m != nil {
		t.Errorf("%v", m)
	}
	if left, _ := os.ReadDir(s.graphicsDir()); len(left) != 0 {
		t.Errorf("it left %v", left)
	}
	bad := filepath.Join(t.TempDir(), "mala.mov")
	_ = os.WriteFile(bad, []byte("hola"), 0o600)
	for f, want := range map[string]error{bad: ErrFile, bad + "x.mov": ErrNotFound, "mala.mov": ErrFile} {
		if _, err := s.AddMedia([]string{f}); err != want {
			t.Errorf("%s: %v", f, err)
		}
	}
}

func TestMovesIn(t *testing.T) {
	keep := func(b string) string {
		p := filepath.Join(t.TempDir(), "x.png")
		_ = os.WriteFile(p, []byte(b), 0o600)
		return p
	}
	const png, head = "\x89PNG\r\n\x1a\n", "\x00\x00\x00\x0dIHDR12345678901234567"
	for b, want := range map[string]int{
		"": stillPicture, "hola": stillPicture, png + head + "\x00\x00\x00\x08acTL": movingPNG, png + head + "\x00\x00\x00\x08IDAT12345678cccc\x00\x00\x00\x08acTL": stillPicture, png + "\xff\xff\xff\xffIHDR123456": stillPicture,
		"RIFFxxxxWEBPVP8Xssss\x02": movingWebP, "RIFFxxxxWEBPVP8Xssss\x10": stillPicture, "RIFFxxxxWEBPVP8 ssss\x02": stillPicture,
	} {
		if got := movesIn(keep(b)); got != want {
			t.Errorf("%q: %d", b, got)
		}
	}
}
