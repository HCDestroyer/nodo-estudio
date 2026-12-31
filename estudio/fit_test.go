package estudio

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestSit(t *testing.T) {
	half := Place{Size: 100, Crop: [4]float64{25, 0, 25, 0}} // the left half, of 960 by 1080
	in := func(p Place, fit string, x, y float64) Place { p.Fit, p.Focus = fit, [2]float64{x, y}; return p }
	full := Place{Size: 100}
	for _, x := range []struct {
		name string
		p    Place
		w, h int
		at   box
		cut  [4]int32
	}{
		{"a big one by hand is whole", full, 3840, 2160, box{0, 0, 1920, 1080}, [4]int32{}},
		{"one of another shape by hand", full, 4000, 3000, box{240, 0, 1440, 1080}, [4]int32{}},
		{"its cut starts where its place does", half, 4000, 3000, box{0, 0, 960, 1080}, [4]int32{667, 0, 667, 0}},
		{"in its size", Place{X: -50, Y: -50, Size: 200}, 3840, 2160, box{-960, -540, 3840, 2160}, [4]int32{}},
		{"whole", in(full, FitWhole, 0, 0), 1080, 1920, box{656.25, 0, 607.5, 1080}, [4]int32{}},
		{"whole in a half", in(half, FitWhole, 0, 0), 1920, 1080, box{0, 270, 960, 540}, [4]int32{}},
		{"covers", in(full, FitCover, 0, 0), 1080, 1920, box{0, 0, 1920, 1080}, [4]int32{0, 657, 0, 656}},
		{"covers from its top", in(full, FitCover, 0, -100), 1080, 1920, box{0, 0, 1920, 1080}, [4]int32{0, 0, 0, 1313}},
		{"covers from its right", in(full, FitCover, 100, 0), 4000, 1000, box{0, 0, 1920, 1080}, [4]int32{2222, 0, 0, 0}},
		{"covers a half", in(half, FitCover, 0, 0), 1920, 1080, box{0, 0, 960, 1080}, [4]int32{480, 0, 480, 0}},
		{"stretched", in(half, FitStretch, 0, 0), 300, 300, box{0, 0, 960, 1080}, [4]int32{}},
	} {
		got := x.p.sit(x.w, x.h, 1920, 1080)
		same := got.cut == x.cut && !got.none
		for i := range got.at {
			same = same && math.Abs(got.at[i]-x.at[i]) < .01
		}
		if !same {
			t.Errorf("%s: %+v", x.name, got)
		}
	}
	// Only the empty side of a tall one is left.
	if s := (Place{Size: 100, Crop: [4]float64{0, 0, 80, 0}}).sit(1080, 1920, 1920, 1080); !s.none {
		t.Errorf("nothing is seen, but %+v", s)
	}
	if s := full.sit(0, 0, 1920, 1080); !s.none {
		t.Errorf("without a picture: %+v", s)
	}
}

// Any picture in any place: something of it is always left, it is never out of its place, and only stretching changes its shape.
func TestSitWithAnything(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	side := func() int { return 1 + int(math.Exp(r.Float64()*math.Log(16384))) }
	for range 300_000 {
		p := Place{X: r.Float64()*300 - 150, Y: r.Float64()*300 - 150, Size: r.Float64() * 1100, Fit: fits[r.IntN(4)], Focus: [2]float64{r.Float64()*300 - 150, r.Float64()*300 - 150}}
		for i := range p.Crop {
			p.Crop[i] = r.Float64() * 110
		}
		if err := p.check(); err != nil {
			t.Fatal(err)
		}
		w, h := side(), side()
		s := p.sit(w, h, 1920, 1080)
		if s.none {
			if p.Fit != FitHand {
				t.Fatalf("%+v of %d by %d is not seen", p, w, h)
			}
			continue
		}
		b := box{p.X * 19.2, p.Y * 10.8, p.W() * 19.2, p.H() * 10.8}
		left := [2]float64{float64(w) - float64(s.cut[0]) - float64(s.cut[2]), float64(h) - float64(s.cut[1]) - float64(s.cut[3])}
		for i := range 2 {
			if s.cut[i] < 0 || s.cut[i+2] < 0 || left[i] < 1 || !(s.at[i+2] > 0) {
				t.Fatalf("%+v of %d by %d: %+v", p, w, h, s)
			}
			if s.at[i] < b[i]-.01 || s.at[i]+s.at[i+2] > b[i]+b[i+2]+.01 {
				t.Fatalf("%+v of %d by %d is out of its place: %+v", p, w, h, s)
			}
		}
		if p.Fit == FitStretch {
			continue
		}
		// Its shape is the same, but for the pixel that a cut cannot part.
		kx, ky := s.at[2]/left[0], s.at[3]/left[1]
		if off := math.Abs(kx-ky) / max(kx, ky); off > 1.5/left[0]+1.5/left[1]+1e-6 {
			t.Fatalf("%+v of %d by %d: %+v changes its shape by %.3f", p, w, h, s, off)
		}
	}
}

func TestCheckFit(t *testing.T) {
	for _, x := range []struct {
		name string
		t    Take
		want []Place
	}{
		{"whole is as it comes", Take{Kind: KindImage, Places: []Place{{Size: 100, Fit: FitWhole}}}, nil},
		{"covers", Take{Kind: KindImage, Places: []Place{{Size: 100, Fit: FitCover, Focus: [2]float64{500, -20}}}}, []Place{{Size: 100, Fit: FitCover, Focus: [2]float64{100, -20}}}},
		{"unknown", Take{Kind: KindImage, Places: []Place{{Size: 50, Fit: "otra", Focus: [2]float64{5, 5}}}}, []Place{{Size: 50}}},
	} {
		if err := x.t.checkPlaces(); err != nil || fmt.Sprint(x.t.Places) != fmt.Sprint(x.want) {
			t.Errorf("%s: %v %+v", x.name, err, x.t.Places)
		}
	}
	if (&Take{Kind: KindImage, Places: []Place{{Size: 100, Focus: [2]float64{math.NaN(), 0}}}}).checkPlaces() == nil {
		t.Error("what is not a number")
	}
	s := Settings{Fit: "otra"}
	if s.repair(); s.Fit != FitHand {
		t.Errorf("%q", s.Fit)
	}
	s.Fit = FitCover
	for kind, want := range map[string]int{KindImage: 1, KindPhone: 1, KindWeb: 0, KindMix: 0, KindSaver: 0} {
		k := Take{Kind: kind}
		if s.fitOf(&k); len(k.Places) != want {
			t.Errorf("%s: %+v", kind, k.Places)
		}
	}
}

// fourColours is a picture of any size with a colour in each corner: red, green, blue and yellow.
func fourColours(t *testing.T, w, h int) string {
	t.Helper()
	m := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.RGBA{220, 0, 0, 255}, color.RGBA{0, 200, 0, 255}, color.RGBA{0, 0, 220, 255}, color.RGBA{220, 220, 0, 255}})
	for y := range h {
		row := m.Pix[y*m.Stride : (y+1)*m.Stride]
		for x := range row {
			row[x] = uint8(2*x/w + 2*y/h*2)
		}
	}
	return keepPNG(t, m, fmt.Sprintf("%dx%d.png", w, h))
}

func keepPNG(t *testing.T, m image.Image, name string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), name)
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, m); err != nil {
		t.Fatal(err)
	}
	return file
}

type dot struct {
	x, y    int // in parts of a hundred
	r, g, b int
}

var red, green, blue, yellow, none = [3]int{220, 0, 0}, [3]int{0, 200, 0}, [3]int{0, 0, 220}, [3]int{220, 220, 0}, [3]int{}

func dots(at ...any) (out []dot) {
	for i := 0; i < len(at); i += 3 {
		c := at[i+2].([3]int)
		out = append(out, dot{at[i].(int), at[i+1].(int), c[0], c[1], c[2]})
	}
	return out
}

// shows waits for a picture of the window that has every dot in its colour.
func shows(t *testing.T, s *Studio, what string, want []dot) {
	t.Helper()
	why := "no picture came"
	for end := time.After(5 * time.Second); ; {
		select {
		case d := <-s.pictures():
			why = ""
			for _, k := range want {
				if c := d.Picture.RGBAAt(k.x*lookW/100, k.y*lookH/100); !near(d.Picture, float64(k.x)/100, float64(k.y)/100, k.r, k.g, k.b) {
					why += fmt.Sprintf(" at %d,%d it is %v and not %d %d %d;", k.x, k.y, c, k.r, k.g, k.b)
				}
			}
			if why == "" {
				return
			}
		case <-end:
			t.Errorf("%s:%s", what, why)
			return
		}
	}
}

// Pictures much bigger than the program, of every shape, in each of the ways, alone and with others.
func TestFitsBigPictures(t *testing.T) {
	s := engine(t, defaults())
	defer func() { s.Close() }()
	corners := dots(2, 2, red, 98, 2, green, 2, 98, blue, 98, 98, yellow)
	for _, x := range []struct {
		w, h  int
		whole []dot // what is seen when all of it is
		first []dot // and when it covers from its left and its top
	}{
		{4000, 3000, dots(5, 50, none, 95, 50, none, 14, 2, red, 86, 98, yellow), nil},
		{3000, 6000, dots(30, 50, none, 70, 50, none, 38, 2, red, 62, 98, yellow), dots(2, 2, red, 98, 2, green, 2, 98, red, 98, 98, green)},
		{12000, 1500, dots(50, 30, none, 50, 70, none, 2, 42, red, 98, 58, yellow), dots(2, 2, red, 98, 2, red, 2, 98, blue, 98, 98, blue)},
		{16384, 1600, dots(50, 30, none, 50, 70, none, 2, 45, red, 98, 55, yellow), dots(2, 2, red, 98, 2, red, 2, 98, blue, 98, 98, blue)},
		{7680, 4320, corners, corners},
		{40, 90, dots(30, 50, none, 70, 50, none, 40, 2, red, 60, 98, yellow), dots(2, 2, red, 98, 2, green, 2, 98, red, 98, 98, green)},
	} {
		k, err := s.AddTake(Take{Name: "grande", Kind: KindImage, File: fourColours(t, x.w, x.h)})
		if err != nil {
			t.Fatal(err)
		}
		try := func(what string, p Place, want []dot) {
			t.Helper()
			if want == nil {
				return
			}
			// The window is not sent the same picture twice: another one goes between them.
			if err := s.TryPlaces(k.ID, nil, []Place{{X: 40, Y: 40, Size: 10}}, "", 0); err != nil {
				t.Fatal(err)
			}
			shows(t, s, "apart", dots(2, 2, none, 98, 98, none))
			if err := s.TryPlaces(k.ID, nil, []Place{p}, "", 0); err != nil {
				t.Fatal(err)
			}
			shows(t, s, fmt.Sprintf("%d by %d, %s", x.w, x.h, what), want)
		}
		try("whole", Place{Size: 100, Fit: FitWhole}, x.whole)
		try("covers", Place{Size: 100, Fit: FitCover}, corners)
		try("by hand", Place{Size: 100}, x.whole)
		try("covers from the first", Place{Size: 100, Fit: FitCover, Focus: [2]float64{-100, -100}}, x.first)
		try("stretched", Place{Size: 100, Fit: FitStretch}, corners)
		try("covers the right half", Place{X: 50, Size: 100, Crop: [4]float64{25, 0, 25, 0}, Fit: FitCover}, dots(20, 50, none, 52, 2, red, 98, 2, green, 52, 98, blue, 98, 98, yellow))
		try("covers with a line", Place{Size: 100, Fit: FitCover, Look: &Look{Edge: 3, Colors: []string{"#ffffff"}}}, dots(20, 20, red, 80, 80, yellow, 50, 1, [3]int{255, 255, 255}))
		if err := s.RemoveTake(k.ID); err != nil {
			t.Fatal(err)
		}
	}
}

// One that no card takes is not left in black: it is said. A photograph of a telephone stands as it was taken.
func TestFitsPhotographs(t *testing.T) {
	s := engine(t, defaults())
	defer func() { s.Close() }()
	if _, err := s.AddTake(Take{Name: "larga", Kind: KindImage, File: fourColours(t, 20000, 100)}); err != ErrBig {
		t.Errorf("a picture of 20000: %v", err)
	}
	f, err := os.Open(fourColours(t, 4000, 3000))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, m, &jpeg.Options{Quality: 92}); err != nil {
		t.Fatal(err)
	}
	// Orientation 6: it was taken with the telephone upright, and is seen turned to the right.
	exif := "\xff\xe1\x00\x22Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00"
	file := filepath.Join(t.TempDir(), "foto.jpg")
	if err := os.WriteFile(file, slices.Concat(b.Bytes()[:2], []byte(exif), b.Bytes()[2:]), 0o600); err != nil {
		t.Fatal(err)
	}
	k, err := s.AddTake(Take{Name: "foto", Kind: KindImage, File: file})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.TryPlaces(k.ID, nil, nil, "", 0); err != nil {
		t.Fatal(err)
	}
	shows(t, s, "upright", dots(27, 50, none, 73, 50, none, 31, 3, blue, 69, 3, red, 31, 97, yellow, 69, 97, green))
}

// A video of a telephone says how it was held in the same way.
func TestFitsVideosOfTelephones(t *testing.T) {
	dir := t.TempDir()
	flat, held := filepath.Join(dir, "a.mp4"), filepath.Join(dir, "b.mp4")
	run := func(args ...string) {
		t.Helper()
		if b, err := exec.Command("ffmpeg", append([]string{"-v", "error", "-y"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
	}
	run("-loop", "1", "-i", fourColours(t, 1280, 720), "-t", "2", "-r", "30", "-pix_fmt", "yuv420p", flat)
	s := engine(t, defaults())
	defer func() { s.Close() }()
	for _, x := range []struct {
		turn int
		want []dot
	}{
		{0, dots(2, 2, red, 98, 2, green, 2, 98, blue, 98, 98, yellow)},
		{90, dots(30, 50, none, 70, 50, none, 38, 3, blue, 62, 3, red, 38, 97, yellow, 62, 97, green)},
		{180, dots(2, 2, yellow, 98, 2, blue, 2, 98, green, 98, 98, red)},
		{270, dots(30, 50, none, 70, 50, none, 38, 3, green, 62, 3, yellow, 38, 97, red, 62, 97, blue)},
	} {
		run("-display_rotation", fmt.Sprint(-x.turn), "-i", flat, "-c", "copy", held)
		if got := filmTurn(held); got != x.turn {
			t.Errorf("%d is read as %d", x.turn, got)
		}
		k, err := s.AddTake(Take{Name: "video", Kind: KindVideo, File: held, Loop: true})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.TryPlaces(k.ID, nil, nil, "", 0); err != nil {
			t.Fatal(err)
		}
		shows(t, s, fmt.Sprint("turned ", x.turn), x.want)
		if err := s.RemoveTake(k.ID); err != nil { // or its file cannot be written again
			t.Fatal(err)
		}
	}
}

// A file cut anywhere, or with anything in it, is only one that is not turned.
func FuzzFilmTurn(f *testing.F) {
	box := func(name string, in ...byte) []byte {
		return append(append([]byte{0, 0, byte((len(in) + 8) >> 8), byte(len(in) + 8)}, name...), in...)
	}
	head := make([]byte, 84)
	head[45], head[53] = 1, 255
	head[77] = 100
	f.Add(box("moov", box("trak", box("tkhd", head...)...)...))
	f.Add([]byte{0, 0, 0, 1, 'm', 'o', 'o', 'v', 255, 255, 255, 255, 255, 255, 255, 255})
	f.Add([]byte{0, 0, 0, 0, 'm', 'o', 'o', 'v', 0, 0, 0, 0, 't', 'r', 'a', 'k'})
	f.Fuzz(func(t *testing.T, b []byte) {
		if v := turnIn(bytes.NewReader(b), 0, int64(len(b)), 0); v%90 != 0 || v < 0 || v > 270 {
			t.Errorf("%d", v)
		}
	})
}

// In a scene of several, a tall one fills its place, also when it is there twice, and also if by itself it is cut or stretched.
func TestFitsInAScene(t *testing.T) {
	set := defaults()
	set.Graphics = nil
	s := engine(t, set)
	defer func() { s.Close() }()
	tall, err := s.AddTake(Take{Name: "vertical", Kind: KindImage, File: fourColours(t, 1080, 1920)})
	if err != nil {
		t.Fatal(err)
	}
	mix, err := s.AddTake(Take{Name: "dos", Kind: KindMix, Layout: "side", Parts: []string{tall.ID, tall.ID}})
	if err != nil {
		t.Fatal(err)
	}
	both := dots(2, 2, red, 48, 2, green, 2, 98, blue, 52, 2, red, 98, 2, green, 98, 98, yellow)
	at := s.State().Takes[1].Places
	if err := s.TryPlaces(mix.ID, mix.Parts, at, "", 0); err != nil {
		t.Fatal(err)
	}
	shows(t, s, "two of them", both)
	_ = s.Go(mix.ID, true)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	// Its own scene changes while both are on air: they are still full.
	for _, p := range [][]Place{{{Size: 100, Fit: FitStretch}}, nil, {{Size: 100, Fit: FitCover, Focus: [2]float64{0, -100}}}, nil} {
		time.Sleep(500 * time.Millisecond)
		if err := s.SetPlaces(tall.ID, nil, p, "", 0); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(500 * time.Millisecond)
	file := s.State().Recording.File
	s.StopRecording()
	until(t, "the recording ends", 8*time.Second, func() bool { return s.State().Recording == nil })
	if n, worst := blackest(t, file); n < 60 || worst > 0 {
		t.Errorf("%d pictures, up to %d %% black", n, worst)
	}
	// Cut in its own scene, it is seen in the other one as it was cut.
	if err := s.SetPlaces(tall.ID, nil, []Place{{Size: 200, Crop: [4]float64{0, 0, 50, 50}}}, "", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.TryPlaces(mix.ID, mix.Parts[:1], []Place{{Size: 100, Fit: FitCover}}, "", 0); err != nil {
		t.Fatal(err)
	}
	shows(t, s, "cut before", dots(20, 50, none, 80, 5, red, 80, 95, red))
}

// A telephone that is turned, on air: what comes is wide, then tall, then wide. It always fills its place, with no black picture.
func TestFitsWhatIsTurned(t *testing.T) {
	dir := t.TempDir()
	var all []byte
	for i, size := range []string{"640x360", "360x640", "640x480", "360x640"} {
		p := filepath.Join(dir, fmt.Sprint(i, ".ts"))
		if b, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=0xe0e0e0:size="+size+":rate=30:duration=1", "-pix_fmt", "yuv420p", "-c:v", "libx264", "-g", "15", "-bf", "0",
			"-output_ts_offset", fmt.Sprint(i), "-f", "mpegts", p).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, b...)
	}
	file := filepath.Join(dir, "gira.ts")
	if err := os.WriteFile(file, bytes.Clone(all), 0o600); err != nil {
		t.Fatal(err)
	}
	set := defaults()
	set.Graphics, set.Fit = nil, FitCover
	s := engine(t, set)
	defer func() { s.Close() }()
	k, err := s.AddTake(Take{Name: "gira", Kind: KindVideo, File: file, Loop: true})
	if err != nil {
		t.Fatal(err)
	}
	if p := s.State().Takes[0].Places; len(p) != 1 || p[0].Fit != FitCover {
		t.Fatalf("the way that was chosen for the new ones: %+v", p)
	}
	until(t, "a picture", 5*time.Second, func() bool { return s.State().Has[k.ID] })
	_ = s.Go(k.ID, true)
	time.Sleep(300 * time.Millisecond)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	sizes := map[[2]int]bool{}
	for end := time.Now().Add(9 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		sizes[s.State().Sizes[k.ID]] = true
	}
	out := s.State().Recording.File
	s.StopRecording()
	until(t, "the recording ends", 8*time.Second, func() bool { return s.State().Recording == nil })
	n, worst := blackest(t, out)
	t.Logf("%d pictures, sizes %v", n, sizes)
	if n < 240 || worst > 0 || len(sizes) < 3 {
		t.Errorf("%d pictures, up to %d %% black, sizes %v", n, worst, sizes)
	}
}

// Of a picture bigger than the program, what is brought close keeps its detail: its lines of one pixel are still apart.
func TestBigPicturesKeepTheirDetail(t *testing.T) {
	set := defaults()
	set.Graphics = nil
	s := engine(t, set)
	defer func() { s.Close() }()
	m := image.NewGray(image.Rect(0, 0, 3840, 2160))
	for i := range m.Pix {
		m.Pix[i] = uint8(i % 3840 / 2 % 2 * 255)
	}
	k, err := s.AddTake(Take{Name: "líneas", Kind: KindImage, File: keepPNG(t, m, "lineas.png")})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlaces(k.ID, nil, []Place{{X: -50, Y: -50, Size: 200}}, "", 0); err != nil { // a pixel of it is one of the program
		t.Fatal(err)
	}
	_ = s.Go(k.ID, true)
	time.Sleep(400 * time.Millisecond)
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1500 * time.Millisecond)
	file := s.State().Recording.File
	s.StopRecording()
	until(t, "the recording ends", 8*time.Second, func() bool { return s.State().Recording == nil })
	p := frame(t, file, "00:00:01", "detalle")
	light := func(x int) int { r, _, _, _ := p.At(x, 540).RGBA(); return int(r >> 8) }
	worst := 255
	for x := 900; x < 1000; x++ {
		worst = min(worst, max(light(x)-light(x+2), light(x+2)-light(x)))
	}
	if worst < 120 {
		t.Errorf("the lines are mixed: %d between one and the next", worst)
	}
}

// What was chosen is still there after closing, for this take and for the next ones.
func TestFitIsRemembered(t *testing.T) {
	s := engine(t, defaults())
	file := fourColours(t, 1500, 3000)
	first, err := s.AddTake(Take{Name: "primera", Kind: KindImage, File: file})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlaces(first.ID, nil, []Place{{Size: 100, Fit: FitCover, Focus: [2]float64{0, -40}}}, "", 0); err != nil {
		t.Fatal(err)
	}
	if s.SetFit("otra") == nil {
		t.Error("a way that does not exist")
	}
	if err := s.SetFit(FitStretch); err != nil {
		t.Fatal(err)
	}
	opt := s.opt
	s.Close()
	if s, err = Open(opt); err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	next, err := s.AddTake(Take{Name: "otra", Kind: KindImage, File: file})
	if err != nil {
		t.Fatal(err)
	}
	st := s.State()
	if p := st.Takes[0].Places; len(p) != 1 || p[0].Fit != FitCover || p[0].Focus[1] != -40 {
		t.Errorf("the first one: %+v", p)
	}
	if p := next.Places; len(p) != 1 || p[0].Fit != FitStretch || st.Fit != FitStretch {
		t.Errorf("the next one: %+v", p)
	}
}

// The places are looked at in every frame: with many inputs it must cost nothing that is felt.
func TestSeatsCostLittle(t *testing.T) {
	s := engine(t, defaults())
	defer func() { s.Close() }()
	k, err := s.AddTake(Take{Name: "una", Kind: KindImage, File: fourColours(t, 800, 1200)})
	if err != nil {
		t.Fatal(err)
	}
	src := s.open[k.ID].src
	began := time.Now()
	const times = 20_000
	for range times {
		src.Size()
	}
	each := time.Since(began) / times
	t.Logf("%v each", each)
	if each > 20*time.Microsecond {
		t.Errorf("%v to look at one", each)
	}
}
