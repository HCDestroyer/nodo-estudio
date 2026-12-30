package estudio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	if err := s.NodoServer("", "", "Mi servidor", "rtmp://127.0.0.1:1/live", &key); err != nil {
		t.Fatalf("a server of its own: %v", err)
	}
	own := s.State().Nodo.Targets[1]
	if !own.Own || !own.HasKey || own.URL != "rtmp://127.0.0.1:1/live" {
		t.Errorf("its own server: %+v", own)
	}
	if err := s.NodoServer(own.ID, "", "Mi servidor", "rtmp://127.0.0.1:2/live", nil); err == nil {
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

// Everything of a broadcast from the studio, with a real server and without touching its panel: signing in, making the
// broadcast, its destination, what is seen before the program begins, the program, another quality in the middle of it, and
// the end. NODO_SERVIDOR and DESTINO are those of the other test; the server must be a new one, without accounts.
func TestManagesANodo(t *testing.T) {
	base, token, ok := strings.Cut(os.Getenv("NODO_SERVIDOR"), " ")
	if !ok {
		t.Skip("NODO_SERVIDOR is not set")
	}
	call := func(method, path string, in any) (int, string) {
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
		return r.StatusCode, string(b)
	}
	type m = map[string]any
	password := Word()[:20]
	if code, b := call("POST", "auth/setup", m{"username": "ana", "password": password}); code != http.StatusCreated {
		t.Fatalf("the account: %d %s", code, b)
	}
	if code, b := call("POST", "services", m{"id": "canal", "name": "Canal del estudio", "enabled": true, "inputs": []m{{"url": "srtla://:5078#latency=1500&streamid=prueba&passphrase=0123456789abcdef"}}, "outputs": []m{},
		"passthrough": true, "backup": m{"mode": "active"}, "profile": m{"serviceId": 1, "pmtPid": 4096, "streams": []m{}}}); code >= 300 {
		t.Fatalf("the channel: %d %s", code, b)
	}
	set := defaults()
	set.Takes = append([]Take{{ID: "a", Name: "a", Kind: KindVideo, File: clip("tono.mp4"), Loop: true, Sound: true, Volume: 100}}, set.Takes...)
	set.Program, set.Output.RecordOnAir, set.Output.Kbps = "a", false, 4000
	s := engine(t, set)
	defer s.Close()
	must := func(what string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	began := time.Now()
	soon := func(what string, most time.Duration, is func(n *NodoState) bool) {
		t.Helper()
		until(t, what, most, func() bool { return is(s.State().Nodo) })
		t.Logf("%5.1f s: %s", time.Since(began).Seconds(), what)
	}
	if err := s.SignNodo(base, "ana", "otra cosa", ""); !errors.Is(err, ErrNodoUser) || s.State().Nodo != nil {
		t.Fatalf("with another password: %v", err)
	}
	must("signing in", s.SignNodo(base+"/#/restream/live", " ana ", password, ""))
	n := s.State().Nodo
	if !n.Whole || !n.Edit || n.ID != "" || len(n.Channels) != 1 || len(n.Broadcasts) != 0 {
		t.Fatalf("after signing in: %+v", n)
	}
	if b, _ := os.ReadFile(s.opt.Settings); bytes.Contains(b, []byte(password)) {
		t.Error("the password was kept")
	}
	must("a new broadcast", s.NodoNew("Boda", n.Channels[0].ID))
	n = s.State().Nodo
	if n.ID == "" || n.Name != "Boda" || !n.Takes || !strings.HasPrefix(s.State().Output.Address, "srtla://") {
		t.Fatalf("the new one: %+v", n)
	}
	key := "clave"
	must("a destination", s.NodoServer("", "custom", "Mi plataforma", os.Getenv("DESTINO"), &key))
	id := s.State().Nodo.Targets[0].ID
	must("the picture without a signal", s.NodoClip(fourColours(t, 2400, 1350)))
	if n = s.State().Nodo; n.Clip == "" || n.Clip == "card" {
		t.Errorf("the picture: %q", n.Clip)
	}
	must("the quality", s.NodoSet(NodoChange{Quality: &NodoQuality{Mode: "encode", Height: 720, Kbps: 2500}}))

	must("on, before the program", s.NodoRun(true))
	soon("people see the picture", 25*time.Second, func(n *NodoState) bool { return n.Targets[0].State == "live" })
	must("on air", s.StartAir())
	until(t, "the server takes it", 15*time.Second, func() bool { a := s.State().Air; return a.Broken == 0 && a.Mbps > 1 })
	soon("the program goes on", 15*time.Second, func(n *NodoState) bool { return n.State == "live" && n.Targets[0].State == "live" })
	must("the words, on air", s.NodoWords("La boda", "En vivo"))
	must("another quality for one, on air", s.NodoSet(NodoChange{Targets: []NodoTargetChange{{ID: id, Quality: &NodoQuality{Mode: "encode", Height: 480, Kbps: 1200}}}}))
	if q := s.State().Nodo.Targets[0].Quality; q == nil || q.Height != 480 {
		t.Errorf("its quality: %+v", q)
	}
	time.Sleep(3 * time.Second)
	soon("the destination goes on with the new quality", 25*time.Second, func(n *NodoState) bool { return n.Targets[0].State == "live" })
	if err := s.NodoNew("Otra", n.Channels[0].ID); !errors.Is(err, ErrOnAir) {
		t.Errorf("another broadcast in the middle of the program: %v", err)
	}
	s.StopAir()
	soon("all is closed", 10*time.Second, func(n *NodoState) bool { return n.State == "off" })

	name := "La boda de Ana"
	must("its name", s.NodoSet(NodoChange{Name: &name}))
	must("out of the broadcast", s.NodoSet(NodoChange{Remove: []string{id}}))
	if n = s.State().Nodo; n.Name != name || len(n.Targets) != 0 || len(n.Saved) != 1 || !n.Saved[0].HasKey {
		t.Errorf("after taking it out: %+v", n)
	}
	must("in again", s.NodoSet(NodoChange{Add: []string{id}}))
	must("forgotten", s.NodoServerOut(id))
	if n = s.State().Nodo; len(n.Targets) != 0 || len(n.Saved) != 0 {
		t.Errorf("after forgetting it: %+v", n)
	}
	must("leaving", s.DropNodo())
	if code, b := call("GET", "restream/studios", nil); code != 200 || strings.Contains(b, "canal") || strings.Contains(b, `"id"`) {
		t.Errorf("the server still has this studio: %d %s", code, b)
	}
}
