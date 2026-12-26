//go:build windows

package estudio

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func paint(t *testing.T, c color.Color) string {
	m := image.NewRGBA(image.Rect(0, 0, 320, 180))
	draw.Draw(m, m.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	f, err := os.Create(filepath.Join(t.TempDir(), "color.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, m); err != nil {
		t.Fatal(err)
	}
	return f.Name()
}

// frame is the picture of a recording at a second.
func frame(t *testing.T, file, at, name string) image.Image {
	out := filepath.Join(os.Getenv("NODO_OUT"), name+".png")
	if b, err := exec.Command("ffmpeg", "-v", "error", "-y", "-ss", at, "-i", file, "-frames:v", "1", out).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func near(m image.Image, x, y float64, r, g, b int) bool {
	at := m.Bounds()
	R, G, B, _ := m.At(int(x*float64(at.Dx())), int(y*float64(at.Dy()))).RGBA()
	d := func(v uint32, w int) bool { k := int(v>>8) - w; return k < 40 && k > -40 }
	return d(R, r) && d(G, g) && d(B, b)
}

func (s *Studio) isDrawn() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.layer.drawn
}

func seconds(d time.Duration) string { return time.Time{}.Add(d).Format("15:04:05.000") }

// What goes over the picture reaches the recording, at its place, and leaves when it is told.
func TestGraphicsGoOverThePicture(t *testing.T) {
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<body style="margin:0"><div style="width:20vw;height:100vh;background:#00f"></div>`))
	}))
	defer page.Close()
	set := defaults()
	set.Takes = []Take{{ID: "wait", Kind: KindWait, Name: "Espera", Title: "Lucía Marroquín", Subtitle: "Conductora", Volume: 100}}
	s := engine(t, set)
	defer s.Close()
	if s.noWeb {
		t.Skip("this engine has no browser")
	}
	files, err := s.AddMedia([]string{paint(t, color.RGBA{255, 0, 0, 255}), paint(t, color.RGBA{0, 255, 0, 255}), paint(t, color.RGBA{255, 0, 255, 255})})
	if err != nil {
		t.Fatal(err)
	}
	files[0].Seconds, files[1].Seconds = 2, 2
	ads, err := s.AddGraphic(Graphic{Name: "Publicidad", Kind: GraphicAds, Items: files[:2], X: 100, Y: 0, Size: 20, Motion: "fade"})
	if err != nil {
		t.Fatal(err)
	}
	logo, err := s.AddGraphic(Graphic{Name: "Logo", Kind: GraphicLogo, Items: files[2:], X: 50, Y: 50, Size: 10, Motion: "none"})
	if err != nil {
		t.Fatal(err)
	}
	web, err := s.AddGraphic(Graphic{Name: "Marcador", Kind: GraphicWeb, URL: page.URL, X: 100, Y: 100, Size: 25})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "the page of the graphics", 25*time.Second, s.isDrawn)
	time.Sleep(time.Second)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	for _, id := range []string{ads.ID, logo.ID, web.ID} {
		if err := s.ShowGraphic(id, true); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(1500 * time.Millisecond)
	first := time.Since(began)
	time.Sleep(2 * time.Second)
	second := time.Since(began)
	for _, id := range []string{"names", logo.ID, web.ID} {
		_ = s.ShowGraphic(id, false)
	}
	time.Sleep(1200 * time.Millisecond)
	third := time.Since(began)
	time.Sleep(700 * time.Millisecond)
	file := s.StopRecording()

	m := frame(t, file, seconds(first), "graficos-1")
	for _, c := range []struct {
		what    string
		x, y    float64
		r, g, b int
	}{{"first ad", .9, .1, 255, 0, 0}, {"logo", .5, .5, 255, 0, 255}, {"web page", .77, .85, 0, 0, 255}, {"lower third", .041, .85, 0xb8, 0xff, 0x3d}} {
		if !near(m, c.x, c.y, c.r, c.g, c.b) {
			t.Errorf("%s: %v", c.what, m.At(int(c.x*float64(m.Bounds().Dx())), int(c.y*float64(m.Bounds().Dy()))))
		}
	}
	if m = frame(t, file, seconds(second), "graficos-2"); !near(m, .9, .1, 0, 255, 0) {
		t.Error("the second ad did not come")
	}
	if m = frame(t, file, seconds(third), "graficos-3"); near(m, .5, .5, 255, 0, 255) || near(m, .77, .85, 0, 0, 255) || near(m, .041, .85, 0xb8, 0xff, 0x3d) {
		t.Error("something stayed")
	}

	// Its page may die, as any other: it is not seen broken, and it comes back.
	if out, err := exec.Command("powershell", "-NoProfile", "-Command", fmt.Sprintf(`Get-CimInstance Win32_Process -Filter "Name='obs-browser-page.exe' and ParentProcessId=%d" | ? { $_.CommandLine -match 'type=renderer' } | %% { Stop-Process -Id $_.ProcessId -Force; 'x' }`, os.Getpid())).CombinedOutput(); err != nil || len(out) == 0 {
		t.Fatalf("%v %s", err, out)
	}
	until(t, "the page went away", 5*time.Second, func() bool { return s.layer.pages.Load() == 0 && !s.isDrawn() })
	until(t, "the page came back", 15*time.Second, s.isDrawn)

	// The files are the library's own, and go with the last graphic that has them.
	kept := filepath.Join(s.graphicsDir(), logo.Items[0].File)
	if _, err := os.Stat(kept); err != nil {
		t.Error(err)
	}
	if err := s.RemoveGraphic(logo.ID); err != nil {
		t.Fatal(err)
	}
	until(t, "the file is deleted", 5*time.Second, func() bool { _, err := os.Stat(kept); return os.IsNotExist(err) })
	if r, err := http.Get("http://" + s.layer.ln.Addr().String() + "/x/events"); err != nil || r.StatusCode != 404 {
		t.Errorf("the layer answers without its key: %v %v", r, err)
	}
}

func TestCheckGraphic(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.png"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ok := func(g Graphic) error { g.Name = "x"; return g.check(dir) }
	good := []Graphic{{Kind: GraphicLower, Style: "barra"}, {Kind: GraphicClock}, {Kind: GraphicLogo, Items: []Item{{File: "a.png"}}}, {Kind: GraphicWeb, URL: "marcador.example/x"}}
	bad := []Graphic{{Kind: "other"}, {Kind: GraphicLogo}, {Kind: GraphicLogo, Items: []Item{{File: "../a.png"}}}, {Kind: GraphicAds, Items: []Item{{File: `C:\x.png`}}}, {Kind: GraphicWeb, URL: "file:///c:/x"}, {Kind: GraphicLower, Style: `x" onload`}}
	for _, g := range good {
		if err := ok(g); err != nil {
			t.Errorf("%+v: %v", g, err)
		}
	}
	for _, g := range bad {
		if ok(g) == nil {
			t.Errorf("accepted: %+v", g)
		}
	}
	g := Graphic{Name: "x", Kind: GraphicLogo, Items: []Item{{File: "a.png"}}, X: 900, Y: -4, Size: 0, Color: "red"}
	if err := g.check(dir); err != nil || g.X != 100 || g.Y != 0 || g.Size != 5 || g.Color[0] != '#' {
		t.Errorf("%+v %v", g, err)
	}
}

func TestOneLowerThirdPerPlace(t *testing.T) {
	low := func(id string, x float64, follow bool) Graphic {
		return Graphic{ID: id, Kind: GraphicLower, X: x, Y: 90, Follow: follow}
	}
	s := Settings{Takes: []Take{{ID: "a", Title: "Ana"}}, Program: "a", Graphics: []Graphic{low("names", 5, true), low("one", 5, false), low("two", 7, false), low("far", 95, false)}}
	seen := func() (ids string) {
		for _, g := range s.drawn(time.Now(), time.Time{}, chosen{}, nil) {
			ids += g.ID + " "
		}
		return ids
	}
	for _, c := range []struct {
		id   string
		on   bool
		want string
	}{{"names", true, "names "}, {"one", true, "one "}, {"far", true, "one far "}, {"two", true, "two far "}, {"two", false, "names far "}} {
		s.show(s.graphic(c.id), c.on)
		if got := seen(); got != c.want {
			t.Errorf("%s %v: %q, not %q", c.id, c.on, got, c.want)
		}
	}
}
