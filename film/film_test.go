package film

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("FILM_CHILD") != "" {
		Serve(filepath.Join(os.Getenv("NODO_MOTOR"), "bin", "64bit"), os.Args[1:], os.Stdout)
		return
	}
	os.Exit(m.Run())
}

func child(from, to string, turn int) *exec.Cmd {
	c := exec.Command(os.Args[0], from, to, strconv.Itoa(turn))
	c.Env = append(os.Environ(), "FILM_CHILD=1")
	return c
}

func ffmpeg(t *testing.T, args ...string) {
	t.Helper()
	if b, err := exec.Command("ffmpeg", append([]string{"-v", "error", "-y"}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
}

func needs(t *testing.T) {
	if os.Getenv("NODO_MOTOR") == "" {
		t.Skip("NODO_MOTOR is not set")
	}
}

// look gives a picture of a video, with what is see-through in it.
func look(t *testing.T, file, at string) image.Image {
	t.Helper()
	b, err := exec.Command("ffmpeg", "-v", "error", "-c:v", "libvpx-vp9", "-ss", at, "-i", file, "-frames:v", "1", "-pix_fmt", "rgba", "-f", "image2pipe", "-c:v", "png", "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	m, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func has(t *testing.T, m image.Image, x, y, r, g, b, a int) {
	t.Helper()
	c, ok := m.(*image.NRGBA)
	if !ok {
		t.Fatalf("%T", m)
	}
	v := c.NRGBAAt(x, y)
	off := func(p uint8, w int) bool { d := int(p) - w; return d > 12 || d < -12 }
	if off(v.A, a) || a > 0 && (off(v.R, r) || off(v.G, g) || off(v.B, b)) {
		t.Errorf("at %d,%d there is %v, not %d %d %d %d", x, y, v, r, g, b, a)
	}
}

// Whatever program wrote it: its colours, what is see-through, also by halves, its size and how long it is.
func TestKeepsWhatIsSeeThrough(t *testing.T) {
	needs(t)
	t.Parallel()
	dir := t.TempDir()
	first := filepath.Join(dir, "a.mov")
	// Orange on the left, half see-through blue in the middle, nothing on the right.
	ffmpeg(t, "-f", "lavfi", "-i", "color=black:s=960x540:r=30:d=2,format=rgba,geq=r='if(lt(X,320),230,20)':g='if(lt(X,320),120,40)':b='if(lt(X,320),30,200)':a='if(lt(X,320),255,if(lt(X,640),128,0))'", "-c:v", "qtrle", first)
	for name, args := range map[string][]string{
		"qtrle.mov": nil, "prores.mov": {"-c:v", "prores_ks", "-profile:v", "4444", "-pix_fmt", "yuva444p10le"}, "png.mov": {"-c:v", "png"}, "cineform.mov": {"-c:v", "cfhd", "-pix_fmt", "gbrap12le"},
		"raw.avi": {"-c:v", "rawvideo", "-pix_fmt", "bgra"}, "ffv1.mkv": {"-c:v", "ffv1", "-pix_fmt", "yuva444p"}, "ut.avi": {"-c:v", "utvideo", "-pix_fmt", "gbrap"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			from, to := first, filepath.Join(dir, name+".webm")
			if args != nil {
				from = filepath.Join(dir, "of-"+name)
				ffmpeg(t, append(append([]string{"-i", first}, args...), from)...)
			}
			far := 0
			if err := Child(child(from, to, 0), func(n int) { far = n }); err != nil {
				t.Fatal(err)
			}
			if far < 90 {
				t.Errorf("it only said %d %%", far)
			}
			b, _ := exec.Command("ffprobe", "-v", "error", "-count_packets", "-show_entries", "stream=codec_name,width,height,nb_read_packets:stream_tags=alpha_mode:format=duration", "-of", "default=nk=1:nw=1", to).Output()
			got := strings.Fields(string(b))
			if len(got) < 6 || got[0] != "vp9" || got[1] != "960" || got[2] != "540" || got[3] != "60" || got[4] != "1" {
				t.Fatalf("%v", got)
			}
			if d, _ := strconv.ParseFloat(got[5], 64); d < 1.98 || d > 2.02 {
				t.Errorf("it lasts %v", d)
			}
			m := look(t, to, "1")
			has(t, m, 150, 270, 230, 120, 30, 255)
			has(t, m, 480, 270, 20, 40, 200, 128)
			has(t, m, 800, 270, 0, 0, 0, 0)
		})
	}
}

// One of a telephone, that films lying down, and one that is too big.
func TestTurnsAndShrinks(t *testing.T) {
	needs(t)
	t.Parallel()
	dir := t.TempDir()
	from, to := filepath.Join(dir, "a.mov"), filepath.Join(dir, "a.webm")
	ffmpeg(t, "-f", "lavfi", "-i", "color=red:s=3840x2160:r=60:d=1,drawbox=x=0:y=0:w=960:h=540:color=blue:t=fill,scale=out_color_matrix=bt709:out_range=tv", "-c:v", "libx264", "-preset", "ultrafast", "-crf", "12", "-pix_fmt", "yuv420p", from)
	for turn, blue := range map[int][2]int{0: {100, 100}, 90: {980, 100}, 180: {1820, 980}, 270: {100, 1820}} {
		to := to + strconv.Itoa(turn) + ".webm"
		if err := Child(child(from, to, turn), nil); err != nil {
			t.Fatal(err)
		}
		m := look(t, to, "0.5")
		w, h := 1920, 1080
		if turn%180 != 0 {
			w, h = h, w
		}
		if m.Bounds().Dx() != w || m.Bounds().Dy() != h {
			t.Fatalf("%d: %v", turn, m.Bounds())
		}
		has(t, m, blue[0], blue[1], 0, 0, 255, 255)
		has(t, m, w/2, h/2, 255, 0, 0, 255)
	}
}

// What is broken, or is something else, ends in words and never in a file.
func TestBrokenFilms(t *testing.T) {
	needs(t)
	t.Parallel()
	dir := t.TempDir()
	good := filepath.Join(dir, "good.mov")
	ffmpeg(t, "-f", "lavfi", "-i", "testsrc=s=320x180:r=30:d=2,format=rgba", "-c:v", "qtrle", good)
	b, err := os.ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	noise := bytes.Clone(b)
	for i := 200; i < len(noise)-3000; i += 37 {
		noise[i] ^= 0x5a
	}
	sound := filepath.Join(dir, "sound.mov")
	ffmpeg(t, "-f", "lavfi", "-i", "sine=d=1", sound)
	long := filepath.Join(dir, "long.mov")
	ffmpeg(t, "-f", "lavfi", "-i", "color=red:s=64x64:r=1:d=700", "-c:v", "qtrle", long)
	keep := func(name string, b []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	for name, c := range map[string]struct {
		file string
		want error
	}{
		"empty": {keep("empty.mov", nil), ErrRead}, "text": {keep("text.mov", []byte("hola")), ErrRead}, "half": {keep("half.mov", b[:len(b)/2]), ErrRead}, "sound": {sound, ErrRead}, "gone": {filepath.Join(dir, "x.mov"), ErrRead},
		"list": {keep("list.mov", []byte("#EXTM3U\n#EXTINF:1,\nhttp://127.0.0.1:1/a.ts\n")), ErrRead}, "others": {keep("others.mov", []byte("ffconcat version 1.0\nfile good.mov\n")), ErrRead}, "long": {long, ErrLong},
	} {
		if err := Child(child(c.file, filepath.Join(dir, "out.webm"), 0), nil); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := Child(child(keep("noise.mov", noise), filepath.Join(dir, "out.webm"), 0), nil); err != nil {
		t.Logf("with noise: %v", err) // any end but to hang
	}
	if err := Child(child(good, filepath.Join(dir, "no", "out.webm"), 0), nil); !errors.Is(err, ErrMake) {
		t.Errorf("to nowhere: %v", err)
	}
	odd := keep("año nuevo ñ 100%.mov", b)
	if err := Child(child(odd, filepath.Join(dir, "salida ñ.webm"), 0), nil); err != nil {
		t.Errorf("a name with accents: %v", err)
	}
}

// It can be left half way.
func TestLeavesHalfWay(t *testing.T) {
	needs(t)
	t.Parallel()
	dir := t.TempDir()
	from := filepath.Join(dir, "a.mov")
	ffmpeg(t, "-f", "lavfi", "-i", "testsrc=s=1920x1080:r=30:d=10,format=rgba", "-c:v", "qtrle", from)
	ctx, stop := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer stop()
	c := exec.CommandContext(ctx, os.Args[0], from, filepath.Join(dir, "a.webm"))
	c.Env = append(os.Environ(), "FILM_CHILD=1")
	began := time.Now()
	if err := Child(c, nil); err == nil || time.Since(began) > 4*time.Second {
		t.Errorf("%v in %v", err, time.Since(began))
	}
}

func TestFitted(t *testing.T) {
	for _, c := range [][4]int{{1920, 1080, 1920, 1080}, {3840, 2160, 1920, 1080}, {1081, 1921, 1080, 1920}, {101, 51, 100, 50}, {1, 1, 2, 2}, {8000, 10, 1920, 2}} {
		if w, h := fitted(c[0], c[1]); w != c[2] || h != c[3] {
			t.Errorf("%v: %d x %d", c, w, h)
		}
	}
}
