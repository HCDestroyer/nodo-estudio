//go:build windows

package estudio

import (
	"bufio"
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
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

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
	log, _ := os.Create(filepath.Join(os.Getenv("NODO_OUT"), t.Name()+".log"))
	t.Cleanup(func() { log.Close() })
	s, err := Open(Options{Root: root, Data: filepath.Join(dir, "motor"), Settings: filepath.Join(dir, "estudio.json"), Phones: "127.0.0.1", Log: func(l string) { log.WriteString(l + "\n") }})
	if err != nil {
		t.Fatal(err)
	}
	return s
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
	if m := s.sheet.Load(); m != nil {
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
	yes := true
	s.Over(&yes, &yes, nil, nil)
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

func TestAirComesBack(t *testing.T) {
	set := defaults()
	at := "srt://127.0.0.1:" + itoa(20000+os.Getpid()%20000) // several copies of this test may run at once
	set.Output.Address, set.Output.Height, set.Output.RecordOnAir = at+"?latency=200", 720, false
	s := engine(t, set)
	defer s.Close()
	out := filepath.Join(os.Getenv("NODO_OUT"), "aire")
	receive := func(name string) *exec.Cmd {
		os.Remove(out + name)
		c := exec.Command("ffmpeg", "-loglevel", "error", "-y", "-analyzeduration", "500000", "-i", at+"?mode=listener", "-c", "copy", out+name)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		return c
	}
	if err := s.StartAir(); err != nil { // with nobody at the other side yet
		t.Fatal(err)
	}
	for i := range 12 {
		began := time.Now()
		s.Over(nil, nil, &[]int{100 + i}[0], nil)
		if d := time.Since(began); d > 300*time.Millisecond {
			t.Errorf("with a dead server the studio takes %v to answer", d)
		}
		time.Sleep(500 * time.Millisecond)
	}
	if s.State().Air.Broken == 0 {
		t.Error("it does not say that nobody answers")
	}
	one := receive("1.ts")
	until(t, "on air", 12*time.Second, func() bool { a := s.State().Air; return a != nil && a.Broken == 0 && a.Mbps > 1 })
	time.Sleep(2 * time.Second)
	one.Process.Kill()
	one.Wait()
	until(t, "it sees the cut", 12*time.Second, func() bool { return s.State().Air.Broken != 0 })
	two := receive("2.ts")
	until(t, "on air again", 12*time.Second, func() bool { return s.State().Air.Broken == 0 })
	time.Sleep(2 * time.Second)
	began := time.Now()
	s.StopAir()
	if d := time.Since(began); d > 5*time.Second || s.State().Air != nil {
		t.Errorf("it took %v to end", d)
	}
	two.Wait()
	for _, n := range []string{"1.ts", "2.ts"} {
		if got := probe(t, out+n); !strings.Contains(got, "h264,1280,720") || !strings.Contains(got, "aac") {
			t.Errorf("%s: %s", n, got)
		}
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
		until(t, "the phone's sound", 4*time.Second, func() bool { return s.Levels()[p.ID] > -30 })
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
		in.ReadString('\n')
		all, _ := in.ReadString('\n') // the data of the first event
		r.Body.Close()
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
