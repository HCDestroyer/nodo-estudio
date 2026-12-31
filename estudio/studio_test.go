//go:build windows

package estudio

import (
	"bufio"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"golang.org/x/sys/windows"

	"nodo/estudio/film"
	"nodo/estudio/mixer"
	"nodo/estudio/web"
)

// TestMain ends as the program does: an engine left open on purpose fails while Windows takes it out.
func TestMain(m *testing.M) {
	if os.Getenv("MIXER_CHILD") != "" { // the process that speaks with a mixer by USB
		mixer.Serve(os.Stdin, os.Stdout, mixer.USB)
		return
	}
	if os.Getenv("FILM_CHILD") != "" {
		film.Serve(filepath.Join(os.Getenv("NODO_MOTOR"), "bin", "64bit"), os.Args[1:], os.Stdout)
		return
	}
	_ = windows.TerminateProcess(windows.CurrentProcess(), uint32(m.Run()))
}

// These need the engine and must run from its folder: see scripts/probar.sh.
func engine(t *testing.T, set Settings) *Studio {
	root := os.Getenv("NODO_MOTOR")
	if root == "" {
		t.Skip("NODO_MOTOR is not set")
	}
	dir := t.TempDir()
	set.Output.Folder = filepath.Join(dir, "video")
	if err := save(filepath.Join(dir, "estudio.json"), set); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(os.Getenv("NODO_OUT"), "motor-"+t.Name()) // the browser lets go of its files a little after it ends
	_ = os.RemoveAll(data)
	log, _ := os.Create(filepath.Join(os.Getenv("NODO_OUT"), t.Name()+".log"))
	t.Cleanup(func() { log.Close() })
	s, err := Open(Options{Root: root, Data: data, Settings: filepath.Join(dir, "estudio.json"), Phones: "127.0.0.1", USB: mixer.Child(mixerChild), Film: filmChild, UI: web.UI(), Log: func(l string) { log.WriteString(l + "\n") }})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mixerChild(ctx context.Context) *exec.Cmd {
	c := exec.CommandContext(ctx, os.Args[0])
	c.Env = append(os.Environ(), "MIXER_CHILD=1")
	return c
}

func filmChild(ctx context.Context, from, to string, turn int) *exec.Cmd {
	c := exec.CommandContext(ctx, os.Args[0], from, to, strconv.Itoa(turn))
	c.Env = append(os.Environ(), "FILM_CHILD=1")
	return c
}

func clip(n string) string { return filepath.Join(os.Getenv("NODO_CLIPS"), n) }

func until(t *testing.T, what string, most time.Duration, f func() bool) {
	t.Helper()
	for end := time.Now().Add(most); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Errorf("not in %v: %s", most, what)
}

func snap(t *testing.T, s *Studio, name string) {
	if m := s.glance(); m != nil {
		f, _ := os.Create(filepath.Join(os.Getenv("NODO_OUT"), name+".png"))
		png.Encode(f, m)
		f.Close()
	}
}

func probe(t *testing.T, file string) string {
	b, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height,nb_read_packets", "-count_packets", "-of", "csv=p=0", file).CombinedOutput()
	if err != nil {
		t.Errorf("%s: %v %s", file, err, b)
	}
	return string(b)
}

func TestTakesSoundAndRecording(t *testing.T) {
	set := defaults()
	set.Output.Height = 720
	s := engine(t, set)
	closed := false
	defer func() {
		if !closed {
			s.Close()
		}
	}()
	a, err := s.AddTake(Take{Name: "Charla", Kind: KindVideo, File: clip("tono.mp4"), Loop: true, Sound: true, Title: "María Pérez", Subtitle: "Directora"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := s.AddTake(Take{Name: "Sala", Kind: KindVideo, File: clip("cam2.mp4"), Loop: true})
	mix, err := s.AddTake(Take{Name: "Las dos", Kind: KindMix, Layout: "corner", Parts: []string{a.ID, b.ID}})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "pictures", 5*time.Second, func() bool { h := s.State().Has; return h[a.ID] && h[b.ID] })
	if err := s.ShowGraphic("clock", true); err != nil && !s.noWeb {
		t.Fatal(err)
	}
	if err := s.StartRecording(); err != nil {
		t.Fatal(err)
	}
	if err := s.Go(a.ID, false); err != nil {
		t.Fatal(err)
	}
	until(t, "the tone", 3*time.Second, func() bool { v := s.Levels()[a.ID]; return v > -30 && v < 0 })
	a.Volume = 50 // 18 dB less
	loud := s.Levels()[a.ID]
	if err := s.ChangeTake(a); err != nil {
		t.Fatal(err)
	}
	until(t, "the fader", 3*time.Second, func() bool { v := s.Levels()[a.ID]; return v < loud-15 && v > loud-21 })
	time.Sleep(1200 * time.Millisecond)
	if st := s.State(); st.Program != a.ID || st.Recording == nil {
		t.Errorf("%+v", st)
	}
	if err := s.RemoveTake(a.ID); err != ErrOnAir {
		t.Errorf("a take on air was removed: %v", err)
	}
	if err := s.Go(mix.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveTake(b.ID); err != ErrOnAir {
		t.Errorf("a take inside the one on air was removed: %v", err)
	}
	time.Sleep(time.Second)
	snap(t, s, "tomas")
	if err := s.Go("wait", false); err != nil {
		t.Fatal(err)
	}
	time.Sleep(800 * time.Millisecond)
	if err := s.RemoveTake(b.ID); err != nil { // and the mix with it
		t.Errorf("%v", err)
	}
	if st := s.State(); len(st.Takes) != 2 || st.Preview != "wait" && st.Preview != a.ID {
		t.Errorf("%+v", st.Takes)
	}
	file := s.StopRecording()
	if got := probe(t, file); !strings.Contains(got, "h264,1280,720") || !strings.Contains(got, "aac") {
		t.Errorf("recording: %s", got)
	}
	keep, _ := os.ReadFile(file)
	os.WriteFile(filepath.Join(os.Getenv("NODO_OUT"), "estudio.mp4"), keep, 0o600)
	s.Close()
	closed = true
	if again, err := Load(s.opt.Settings); err != nil || again.Program != "wait" || again.take(a.ID).Volume != 50 {
		t.Errorf("%+v %v", again, err)
	}
}

func TestPhoneIsACamera(t *testing.T) {
	set := defaults()
	set.Output.Height = 720
	s := engine(t, set)
	defer s.Close()
	p, err := s.AddTake(Take{Name: "Teléfono", Kind: KindPhone})
	if err != nil {
		t.Fatal(err)
	}
	link, err := s.phoneLink(p.ID)
	if err != nil || !strings.HasPrefix(link["link"], "moblin://?%7B") {
		t.Fatalf("%v %v", link, err)
	}
	if s.State().Has[p.ID] {
		t.Error("it has a picture before the phone calls")
	}
	send := func(url string) *exec.Cmd {
		c := exec.Command("ffmpeg", "-loglevel", "error", "-re", "-stream_loop", "-1", "-i", clip("tono.mp4"), "-c", "copy", "-bsf:v", "h264_mp4toannexb", "-f", "mpegts", url)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		return c
	}
	wrong := send(strings.Split(link["url"], "?")[0] + "?passphrase=otraclavedistinta")
	time.Sleep(2 * time.Second)
	wrong.Process.Kill()
	wrong.Wait()
	if s.State().Has[p.ID] {
		t.Error("a phone with another key came in")
	}
	for i := range 2 {
		c := send(link["url"])
		until(t, "the phone's picture", 8*time.Second, func() bool { return s.State().Has[p.ID] })
		until(t, "the phone's sound", 4*time.Second, func() bool { v := s.Levels()[p.ID]; return v > -30 && v < 0 })
		if i == 0 {
			snap(t, s, "telefono")
		}
		c.Process.Kill()
		c.Wait()
		until(t, "it leaves", 12*time.Second, func() bool { return !s.State().Has[p.ID] })
	}
}

func TestPageAndPhonePage(t *testing.T) {
	set := defaults()
	set.Output.Address, set.Output.Height = "rtmp://127.0.0.1:9/live/secreto", 720
	s := engine(t, set)
	defer s.Close()
	ui := fstest.MapFS{"index.html": {Data: []byte("hola")}}
	for _, phone := range []bool{false, true} {
		v := NewServer(s, ui, nil)
		v.phone = phone
		h := httptest.NewServer(v)
		jar, _ := cookiejar.New(nil)
		c := &http.Client{Jar: jar}
		if r, _ := c.Get(h.URL + "/api/devices"); r.StatusCode != 401 {
			t.Errorf("without a key: %d", r.StatusCode)
		}
		if r, _ := c.Get(h.URL + "/enter?k=x"); r.StatusCode != 403 {
			t.Errorf("with a wrong key: %d", r.StatusCode)
		}
		if r, err := c.Get(v.Enter(strings.TrimPrefix(h.URL, "http://"))); err != nil || r.StatusCode != 200 {
			t.Fatalf("%v %v", r, err)
		}
		do := func(body, origin string) int {
			q, _ := http.NewRequest("POST", h.URL+"/api/do", strings.NewReader(body))
			q.Header.Set("Origin", origin)
			r, err := c.Do(q)
			if err != nil {
				t.Fatal(err)
			}
			io.Copy(io.Discard, r.Body)
			r.Body.Close()
			return r.StatusCode
		}
		if n := do(`{"do":"prepare","id":"wait"}`, "http://otra.example"); n != 403 {
			t.Errorf("from another page: %d", n)
		}
		if n := do(`{"do":"prepare","id":"wait"}`, h.URL); n != 200 {
			t.Errorf("prepare: %d", n)
		}
		want := 200
		if phone {
			want = 422
		}
		if n := do(`{"do":"dismiss"}`, h.URL); n != want {
			t.Errorf("phone %v, something of the computer: %d", phone, n)
		}
		r, err := c.Get(h.URL + "/api/events")
		if err != nil {
			t.Fatal(err)
		}
		in := bufio.NewReader(r.Body)
		all := ""
		for err == nil && !strings.HasPrefix(all, "data: {") { // the state is the first thing that comes
			all, err = in.ReadString('\n')
		}
		r.Body.Close()
		if !strings.Contains(all, `"takes"`) {
			t.Fatalf("phone %v: no state: %v", phone, err)
		}
		if strings.Contains(all, "secreto") == phone {
			t.Errorf("phone %v: %s", phone, all)
		}
		until(t, "small pictures", 3*time.Second, func() bool { return s.Sheet() != nil })
		p, err := c.Get(h.URL + "/api/sheet.jpg")
		if err != nil || p.StatusCode != 200 {
			t.Fatal(err)
		}
		if m, _, err := image.DecodeConfig(p.Body); err != nil || m.Width != 1280 || m.Height != 180 {
			t.Errorf("sheet %+v %v", m, err)
		}
		h.Close()
	}
	s.Check()
	until(t, "the check", 8*time.Second, func() bool { return !s.State().Review.Running })
	got, _ := json.Marshal(s.State().Review)
	t.Logf("review %s", got)
	if !strings.Contains(string(got), `"id":"server","state":"bad","why":"silent"`) {
		t.Error("a dead server passes the check")
	}
}

// Screens are captured only by a program that asks for real pixels; without it the picture stays empty and nothing is said.
func TestScreenHasAPicture(t *testing.T) {
	s := engine(t, defaults())
	defer s.Close()
	d := s.Devices()
	if len(d.Screens) == 0 {
		t.Skip("no screen here")
	}
	k, err := s.AddTake(Take{Name: "pantalla", Kind: KindScreen, Device: d.Screens[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	until(t, "the screen has a picture", 8*time.Second, func() bool { return s.State().Has[k.ID] })
}
