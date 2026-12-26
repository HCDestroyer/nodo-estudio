package estudio

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"nodo/estudio/uplink"
)

// The whole way with a real server: its panel gives a link, the studio goes on air by two connections and the server takes
// it to a destination. NODO_SERVIDOR is the address of a test server and its token, with a space between. DESTINO is an RTMP
// address, seen from the server, where something waits.
func TestAirThroughANodo(t *testing.T) {
	base, token, ok := strings.Cut(os.Getenv("NODO_SERVIDOR"), " ")
	if !ok {
		t.Skip("NODO_SERVIDOR is not set")
	}
	call := func(method, path string, in, out any) {
		t.Helper()
		b, _ := json.Marshal(in)
		req, _ := http.NewRequest(method, base+"/api/v1/"+path, bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ = io.ReadAll(r.Body)
		if r.StatusCode >= 300 {
			t.Fatalf("%s %s: %d %s", method, path, r.StatusCode, b)
		}
		if out != nil {
			_ = json.Unmarshal(b, out)
		}
	}
	type m = map[string]any
	call("POST", "services", m{"id": "estudio", "name": "Estudio", "enabled": true, "inputs": []m{{"url": "srtla://:5077#latency=1500&streamid=prueba&passphrase=0123456789abcdef"}}, "outputs": []m{},
		"passthrough": true, "backup": m{"mode": "active"}, "profile": m{"serviceId": 1, "pmtPid": 4096, "streams": []m{}}}, nil)
	var d, b struct{ ID string }
	call("POST", "restream/destinations", m{"name": "Destino", "platform": "custom", "url": os.Getenv("DESTINO"), "key": "clave"}, &d)
	call("POST", "restream/broadcasts", m{"name": "Noticias", "source": m{"kind": "service", "id": "estudio"}, "targets": []m{{"id": d.ID}}, "quality": m{"mode": "auto"}, "backup": m{"clip": "card"}}, &b)
	var invite struct{ Code string }
	call("POST", "restream/broadcasts/"+b.ID+"/studios", nil, &invite)

	set := defaults()
	set.Takes = append([]Take{{ID: "a", Name: "a", Kind: KindVideo, File: clip("tono.mp4"), Loop: true, Sound: true, Volume: 100}}, set.Takes...)
	set.Program, set.Output.RecordOnAir, set.Output.Kbps = "a", false, 4000
	s := engine(t, set)
	defer s.Close()
	if err := s.PairNodo(base + "/estudio/" + invite.Code); err != nil {
		t.Fatal(err)
	}
	st := s.State()
	u, _ := url.Parse(base)
	if !strings.HasPrefix(st.Output.Address, "srtla://"+u.Hostname()+":5077?") || st.Nodo == nil || !st.Nodo.Takes || st.Nodo.Links {
		t.Fatalf("connected: %+v %+v", st.Output, st.Nodo)
	}
	if err := s.NodoWords("Edición de la noche", "Con entrevistas"); err != nil || s.State().Nodo.Title != "Edición de la noche" {
		t.Errorf("words: %v", err)
	}
	key := "otra"
	if err := s.NodoServer("", "Mi servidor", "rtmp://127.0.0.1:1/live", &key); err != nil {
		t.Fatalf("a server of its own: %v", err)
	}
	own := s.State().Nodo.Targets[1]
	if !own.Own || !own.HasKey || own.URL != "rtmp://127.0.0.1:1/live" {
		t.Errorf("its own server: %+v", own)
	}
	if err := s.NodoServer(own.ID, "Mi servidor", "rtmp://127.0.0.1:2/live", nil); err == nil {
		t.Error("the key went to another address")
	}
	if err := s.NodoServerOut(own.ID); err != nil || len(s.State().Nodo.Targets) != 1 {
		t.Errorf("it was not removed: %v", err)
	}
	by := func(id string) uplink.Path {
		return uplink.Path{ID: id, Name: id, Kind: uplink.KindCable, Key: id, Dial: func(_ context.Context, to *net.UDPAddr) (net.Conn, error) { return net.DialUDP("udp4", nil, to) }}
	}
	s.mu.Lock()
	s.fixedNets = []uplink.Path{by("una"), by("otra")}
	s.useNetworks(s.fixedNets)
	s.mu.Unlock()
	began := time.Now()
	if err := s.StartAir(); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		what string
		is   func() bool
	}{{"a connection", func() bool {
		return s.State().Networks[0].State == uplink.StateLive || s.State().Networks[1].State == uplink.StateLive
	}},
		{"the server takes it", func() bool { return s.State().Air.Mbps > 0 }}, {"the broadcast", func() bool { return s.State().Nodo.State == "live" }}} {
		until(t, x.what, 15*time.Second, x.is)
		t.Logf("%s in %v", x.what, time.Since(began).Round(100*time.Millisecond))
	}
	live := func() int {
		n := 0
		for _, x := range s.State().Networks {
			if x.State == uplink.StateLive {
				n++
			}
		}
		return n
	}
	until(t, "the destination is live", 20*time.Second, func() bool { n := s.State().Nodo; return n.Targets[0].State == "live" })
	t.Logf("%+v", s.State().Nodo)
	if live() != 1 {
		t.Errorf("without a license it goes by %d connections", live())
	}
	// The connection it uses is lost: the other takes its place.
	for i, x := range s.State().Networks {
		if x.State == uplink.StateLive {
			s.mu.Lock()
			s.fixedNets = []uplink.Path{s.fixedNets[1-i]}
			s.useNetworks(s.fixedNets)
			s.mu.Unlock()
		}
	}
	time.Sleep(4 * time.Second)
	until(t, "the other connection takes its place", 6*time.Second, func() bool { a := s.State().Air; return a.Broken == 0 && a.Mbps > 1 && live() == 1 })
	until(t, "the destination is live again", 10*time.Second, func() bool { return s.State().Nodo.Targets[0].State == "live" })
	s.StopAir()
	var over struct {
		Live   bool
		Status struct{ State string }
	}
	call("PUT", "restream/broadcasts/"+b.ID+"/targets/"+d.ID, m{"off": false}, &over)
	if over.Live || over.Status.State != "off" {
		t.Errorf("the destinations stayed open: %+v", over)
	}
}
