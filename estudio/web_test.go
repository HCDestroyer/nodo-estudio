package estudio

import (
	"bytes"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A web page is a take: it is drawn, and what it leaves empty is transparent over the rest.
func TestWebPageIsATake(t *testing.T) {
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<body style="margin:0"><div style="width:50vw;height:100vh;background:#0c0"></div>`))
	}))
	defer page.Close()
	s := engine(t, defaults())
	defer s.Close()
	k, err := s.AddTake(Take{Name: "web", Kind: KindWeb, URL: page.URL})
	if err != nil {
		t.Fatal(err)
	}
	green := func() bool {
		m := s.sheet.Load()
		if m == nil || !s.State().Has[k.ID] {
			return false
		}
		r, g, _, _ := m.At(40, 90).RGBA()
		r2, g2, _, _ := m.At(250, 90).RGBA()
		return g > 0x8000 && r < 0x4000 && g2 < 0x4000 && r2 < 0x4000
	}
	began := time.Now()
	until(t, "the page is drawn", 20*time.Second, green)
	t.Logf("in %.1f s", time.Since(began).Seconds())
	snap(t, s, "web")
}

// A page can be used: touched, written in, scrolled, loaded again and taken back to its address.
func TestAPageIsUsed(t *testing.T) {
	heard := make(chan string, 200)
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/say" {
			heard <- r.URL.RawQuery
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<body style="margin:0;height:4000px;background:#fff"><input id=i style="position:absolute;left:0;top:0;width:50vw;height:20vh;font-size:60px"><button style="position:absolute;left:50vw;top:0;width:50vw;height:20vh" onclick="say('click');this.style.background='#0c0'">x</button><a href="/other" style="position:absolute;left:0;top:50vh;width:50vw;height:30vh;background:#00c"></a>
<script>let n=Promise.resolve();const say=(x)=>{n=n.then(()=>fetch('/say?'+encodeURIComponent(x)))};say('open:'+location.pathname+':'+innerWidth);i.oninput=()=>say('text:'+i.value);i.onkeydown=(e)=>{if(e.key=='Enter')say('enter')};onscroll=()=>say('scroll');onresize=()=>say('size:'+innerWidth);</script>`))
	}))
	defer page.Close()
	s := engine(t, defaults())
	defer func() { s.Close() }()
	k, err := s.AddTake(Take{Name: "web", Kind: KindWeb, URL: page.URL + "/first"})
	if err != nil {
		t.Fatal(err)
	}
	wait := func(want string) {
		t.Helper()
		end := time.After(15 * time.Second)
		for {
			select {
			case got := <-heard:
				if got == want {
					return
				}
			case <-end:
				t.Fatalf("it never said %s", want)
			}
		}
	}
	wait("open%3A%2Ffirst%3A1920")
	do := func(all ...Touch) {
		t.Helper()
		if err := s.TouchPage(k.ID, all); err != nil {
			t.Fatal(err)
		}
	}
	click := func(x, y float64) {
		t.Helper()
		do(Touch{Kind: "focus"}, Touch{Kind: "move", X: x, Y: y}, Touch{Kind: "down", X: x, Y: y, Clicks: 1}, Touch{Kind: "up", X: x, Y: y, Clicks: 1})
	}
	click(0.75, 0.1)
	wait("click")
	until(t, "the picture shows it", 5*time.Second, func() bool {
		b, err := s.PagePicture(k.ID)
		if err != nil {
			return false
		}
		m, err := jpeg.Decode(bytes.NewReader(b))
		if err != nil || m.Bounds().Dx() != lookW {
			return false
		}
		r, g, _, _ := m.At(700, 20).RGBA()
		return g > 0x9000 && r < 0x4000
	})
	click(0.2, 0.1)
	for _, c := range []struct {
		vk   int
		text string
	}{{'A', "a"}, {0, "ñ"}, {'1', "1"}} {
		do(Touch{Kind: "key", Code: c.vk, Text: c.text}, Touch{Kind: "keyup", Code: c.vk})
	}
	wait("text%3Aa%C3%B11")
	do(Touch{Kind: "key", Code: 8, Text: "\b"}, Touch{Kind: "keyup", Code: 8})
	wait("text%3Aa%C3%B1")
	do(Touch{Kind: "key", Code: 'A', Ctrl: true}, Touch{Kind: "keyup", Code: 'A', Ctrl: true}, Touch{Kind: "key", Code: 'Z', Text: "z"})
	wait("text%3Az")
	do(Touch{Kind: "key", Code: 13, Text: "\r"}, Touch{Kind: "keyup", Code: 13})
	wait("enter")
	do(Touch{Kind: "wheel", X: 0.7, Y: 0.6, DY: -200})
	wait("scroll")
	do(Touch{Kind: "reload"})
	wait("open%3A%2Ffirst%3A1920")
	do(Touch{Kind: "home"}) // also after it went somewhere else, and at the top again
	wait("open%3A%2Ffirst%3A1920")
	time.Sleep(500 * time.Millisecond)
	click(0.2, 0.6)
	wait("open%3A%2Fother%3A1920")
	do(Touch{Kind: "home"})
	wait("open%3A%2Ffirst%3A1920")
	z := *s.set.take(k.ID)
	z.Zoom = 150
	if err := s.ChangeTake(z); err != nil {
		t.Fatal(err)
	}
	wait("size%3A1280") // without losing what was done in it
	if s.TouchPage("wait", []Touch{{Kind: "move"}}) == nil || s.TouchPage(k.ID, []Touch{{Kind: "key", Text: "ab"}}) == nil {
		t.Error("it takes anything")
	}
	if _, err := s.PagePicture(k.ID); err != nil {
		t.Error(err)
	}
	if err := s.RemoveTake(k.ID); err != nil { // while someone uses it
		t.Fatal(err)
	}
	if _, err := s.PagePicture(k.ID); err == nil {
		t.Error("a page that is gone has a picture")
	}
}
