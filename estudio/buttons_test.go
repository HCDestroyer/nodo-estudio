package estudio

import (
	"fmt"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCheckButtons(t *testing.T) {
	ok := []Button{{Name: " Gol ", Color: "red", Key: "g", Steps: []Step{{Do: StepPlay, ID: "x", Kind: "home", N: 1}, {Do: StepWait, N: 9999}, {Do: StepLink, URL: "http://10.0.0.1/a?b=1"}}}, {Name: "Otro", Key: "G", Steps: []Step{{Do: StepGo, URL: "http://x/"}}}, {Name: "R", Key: "R", Steps: []Step{{Do: StepAds}}}}
	got, err := checkButtons(ok)
	if err != nil || got[0].Name != "Gol" || got[0].Color != "" || got[0].Key != "G" || got[1].Key != "" || got[2].Key != "" || got[0].Steps[1].N != 600 || got[1].Steps[0].URL != "" || got[0].ID == "" || got[0].ID == got[1].ID {
		t.Errorf("%+v %v", got, err)
	}
	if ok[0].Steps[1].N != 9999 {
		t.Error("it changed what it was given")
	}
	for _, x := range []Step{{Do: "x"}, {Do: StepTake}, {Do: StepGo, ID: "a"}, {Do: StepPlay, ID: "a", Kind: "x"}, {Do: StepLink, URL: "file:///c:/x"}, {Do: StepLink, URL: "javascript:1"}, {Do: StepLink}, {Do: StepPilot}} {
		if _, err := checkButtons([]Button{{Name: "a", Steps: []Step{x}}}); err == nil {
			t.Errorf("%+v", x)
		}
	}
	if _, err := checkButtons([]Button{{Name: "a"}}); err == nil {
		t.Error("a button that does nothing")
	}
	for in, want := range map[string]string{"https://reel.example/c/abcdefgh": "c https://reel.example/c/abcdefgh", "http://10.0.0.1:8080/o/abcdefgh?debug=1": "o http://10.0.0.1:8080/o/abcdefgh", "https://x.example/tv/c/abcdefgh/": "c https://x.example/tv/c/abcdefgh", "https://x.example/c/": " ", "ftp://x/c/abcdefgh": " ", "https://x.example/m/abcdefgh": " "} {
		if k, b := reelLink(in); k+" "+b != want {
			t.Errorf("%s: %q %q", in, k, b)
		}
	}
}

// overlay is a ReelStore of a few lines: an L that is seen or not.
func overlay(t *testing.T) (base string, on *atomic.Bool, asked *atomic.Int32) {
	on, asked = &atomic.Bool{}, &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/c/control1/state":
			fmt.Fprintf(w, `{"id":"o1","rev":%d,"scene":null,"scenes":[{"id":"s 1","name":"Previa","pad":{"label":null,"color":null,"hidden":false}},{"id":"s2","name":"x","pad":{"hidden":true}}],"layers":[{"id":"ele","name":"Publicidad en L","pad":{"label":"Ele","color":"#ff0000"},"visible":%v,"enabled":true}]}`, asked.Load(), on.Load())
		case r.URL.Path == "/o/salida12/state":
			_, _ = w.Write([]byte(`{"id":"o1","rev":0,"layers":[{"id":"ele","zones":[{"role":"image","x":0,"y":0,"w":100,"h":100},{"role":"window","x":20,"y":0,"w":80,"h":80}]}]}`))
		case r.URL.Path == "/o/salida12": // see-through in the hole, green around
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<body style="margin:0"><div style="position:fixed;left:0;top:0;width:20vw;height:100vh;background:#0f0"></div><div style="position:fixed;left:0;bottom:0;width:100vw;height:20vh;background:#0f0"></div>`))
		case r.URL.Path == "/c/control1/do/layer/ele/show", r.URL.Path == "/c/control1/do/layer/ele/hide":
			on.Store(strings.HasSuffix(r.URL.Path, "show"))
			asked.Add(1)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL, on, asked
}

func TestReelButtons(t *testing.T) {
	base, _, _ := overlay(t)
	b, link, err := ReelButtons(base + "/c/control1?x")
	if err != nil || link != base+"/c/control1" || len(b) != 2 || b[0].Steps[0].URL != link+"/do/scene/s%201" || b[1].Name != "Ele" || b[1].Color != "#ff0000" {
		t.Fatalf("%+v %q %v", b, link, err)
	}
	if _, _, err := ReelButtons(base + "/o/salida12"); err != ErrReel {
		t.Error("the link of what is seen:", err)
	}
	if _, _, err := ReelButtons(base + "/c/otracosa"); err != ErrRefused {
		t.Error("a link that is gone:", err)
	}
	if _, _, err := ReelButtons("http://127.0.0.1:1/c/abcdefgh"); err != ErrSilent || strings.Contains(err.Error(), "abcdefgh") {
		t.Error("nobody there:", err)
	}
}

// A press does several things, and the L of ReelStore shrinks the program to its hole. With REEL_SALIDA and REEL_CONTROL it
// is a true ReelStore.
func TestButtonsAndTheLOfReelStore(t *testing.T) {
	base, on, asked := overlay(t)
	out, control := base+"/o/salida12", base+"/c/control1"
	real := os.Getenv("REEL_SALIDA") != ""
	if real {
		out, control = os.Getenv("REEL_SALIDA"), os.Getenv("REEL_CONTROL")
	}
	s := engine(t, defaults())
	defer s.Close()
	if s.noWeb {
		t.Skip("this engine has no browser")
	}
	red, err := s.AddTake(Take{Name: "rojo", Kind: KindImage, File: paint(t, color.RGBA{255, 0, 0, 255})})
	if err != nil {
		t.Fatal(err)
	}
	web, err := s.AddGraphic(Graphic{Name: "ReelStore", Kind: GraphicWeb, URL: out, Size: 100})
	if err != nil {
		t.Fatal(err)
	}
	pads, link, err := ReelButtons(control)
	if err != nil {
		t.Fatal(err)
	}
	mine := Button{Name: "Todo", Steps: []Step{{Do: StepTake, ID: red.ID, Kind: "cut"}, {Do: StepGraphic, ID: web.ID, Kind: "show"}, {Do: StepWait, N: 10}, {Do: StepRecord}}}
	if err := s.SetButtons(append(pads, mine), link); err != nil {
		t.Fatal(err)
	}
	until(t, "the red one", 5*time.Second, func() bool { return s.State().Has[red.ID] })
	time.Sleep(3 * time.Second)
	b := s.State().Buttons
	all, ele := b[len(b)-1].ID, b[len(b)-2].ID
	if err := s.Press(all); err != nil {
		t.Fatal(err)
	}
	if s.Press(all) != ErrBusy {
		t.Error("the same button twice at once")
	}
	st := s.State()
	if st.Program != red.ID || st.Recording != nil {
		t.Error("it did not wait", st.Program)
	}
	until(t, "the recording", 4*time.Second, func() bool { return s.State().Recording != nil })
	began := time.Now()
	time.Sleep(1500 * time.Millisecond)
	if err := s.Press(ele); err != nil {
		t.Fatal(err)
	}
	lit := func() bool { return strings.Contains(strings.Join(s.State().Lit, " "), ele) }
	until(t, "the button is lit", 4*time.Second, lit)
	time.Sleep(3 * time.Second)
	inside := time.Since(began)
	time.Sleep(500 * time.Millisecond)
	if err := s.Press(ele); err != nil {
		t.Fatal(err)
	}
	until(t, "the button is dark", 4*time.Second, func() bool { return !lit() })
	time.Sleep(2 * time.Second)
	back := time.Since(began)
	time.Sleep(700 * time.Millisecond)
	file := s.StopRecording()
	if !real && (on.Load() || asked.Load() != 2) {
		t.Error("the trigger link:", on.Load(), asked.Load())
	}
	s.mu.Lock()
	in, at := s.frame.in, s.frame.at
	s.mu.Unlock()
	if in {
		t.Error("the program stayed small", at)
	}
	m := frame(t, file, seconds(inside), "ele-dentro"+map[bool]string{true: "-real"}[real])
	if real {
		return // its design is looked at in the picture
	}
	if !near(m, .1, .4, 0, 255, 0) || !near(m, .6, .9, 0, 255, 0) || !near(m, .23, .04, 255, 0, 0) || !near(m, .97, .77, 255, 0, 0) {
		t.Error("the program is not in the hole")
	}
	if m = frame(t, file, seconds(back), "ele-fuera"); !near(m, .6, .4, 255, 0, 0) || !near(m, .97, .1, 255, 0, 0) {
		t.Error("the program is not whole")
	}
}
