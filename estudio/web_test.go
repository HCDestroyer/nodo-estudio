package estudio

import (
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
