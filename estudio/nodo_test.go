package estudio

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestTheLinkOfThePanel(t *testing.T) {
	for in, want := range map[string][2]string{
		"https://tv.example/estudio/ABCD2345":                {"https://tv.example", "ABCD2345"},
		" http://10.0.0.1:8880/estudio/abcd-2345 ":           {"http://10.0.0.1:8880", "ABCD2345"},
		"https://tv.example/nodo/estudio/ABCD2345":           {"https://tv.example/nodo", "ABCD2345"},
		"http://10.0.0.1:8880 ABCD-2345":                     {"http://10.0.0.1:8880", "ABCD2345"},
		"tv.example/estudio/ABCD2345":                        {"https://tv.example", "ABCD2345"},
		"https://tv.example/":                                {},
		"https://tv.example/estudio/ABC":                     {},
		"file:///c:/estudio/ABCD2345":                        {},
		"https://someone:secret@tv.example/estudio/ABCD2345": {},
	} {
		server, code, err := parseNodo(in)
		if server != want[0] || code != want[1] || (err == nil) != (want[0] != "") {
			t.Errorf("%q: %q %q %v", in, server, code, err)
		}
	}
}

// server is a Nodo that keeps what it was asked.
type server struct {
	*httptest.Server
	mu    sync.Mutex
	asked []string
	dead  bool
	gone  bool
}

func newServer(t *testing.T) *server {
	v := &server{}
	state := map[string]any{"name": "Noticias", "title": "Hoy", "state": "off", "links": true,
		"receive": []string{"srtla://{host}:5000?latency=2000&streamid=a&passphrase=abcdefghij", "srt://{host}:7000?latency=500"},
		"targets": []map[string]any{{"id": "yt", "name": "Canal", "platform": "youtube", "words": true}}}
	v.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v.mu.Lock()
		defer v.mu.Unlock()
		if v.dead {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if r.URL.Path == "/api/v1/studio/pair" {
			var in struct{ Code string }
			_ = json.NewDecoder(r.Body).Decode(&in)
			if in.Code != "ABCD2345" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"key": "the-key", "studio": state})
			return
		}
		if v.gone || r.Header.Get("Authorization") != "Bearer the-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet {
			v.asked = append(v.asked, r.Method+r.URL.Path[len("/api/v1/studio"):])
		}
		_ = json.NewEncoder(w).Encode(state)
	}))
	t.Cleanup(v.Close)
	return v
}

func (v *server) set(dead, gone bool) { v.mu.Lock(); v.dead, v.gone = dead, gone; v.mu.Unlock() }

func (v *server) has(what string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return slices.Contains(v.asked, what)
}

func TestTheDestinationsFollowTheAir(t *testing.T) {
	v := newServer(t)
	address := ""
	n := newNodo(NodoLink{}, func(a string) { address = a })
	ctx := context.Background()
	if err := n.pair(ctx, v.URL+"/estudio/WRNG2345"); !errors.Is(err, ErrNodoCode) || n.state() != nil {
		t.Fatalf("a wrong code: %v", err)
	}
	if err := n.pair(ctx, v.URL+"/estudio/ABCD2345"); err != nil {
		t.Fatal(err)
	}
	if want := "srtla://127.0.0.1:5000?latency=2000&streamid=a&passphrase=abcdefghij"; address != want {
		t.Errorf("address %q", address)
	}
	if st := n.state(); !st.Known || !st.Takes || st.Name != "Noticias" || len(st.Targets) != 1 || !st.Targets[0].Words {
		t.Errorf("state %+v", st)
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() { n.run(stop); close(done) }()
	v.set(true, false)
	n.onAir()
	until(t, "it does not answer", 5*time.Second, func() bool { st := n.state(); return st.Trouble == "silent" && st.Opening && len(st.Targets) == 1 })
	v.set(false, false)
	until(t, "the destinations open", 5*time.Second, func() bool { return v.has("POST/start") && !n.state().Opening })
	n.offAir()
	if !v.has("POST/stop") || n.state().Closing {
		t.Error("the destinations did not close")
	}
	v.set(false, true)
	until(t, "the panel took it away", 5*time.Second, func() bool { return n.state().Trouble == "gone" })
	close(stop)
	<-done
	v.set(false, false)
	n.drop(ctx)
	if n.state() != nil || !v.has("DELETE") {
		t.Error("it was not dropped")
	}
}

func TestTheKeyOfTheServerStaysInside(t *testing.T) {
	st := State{Settings: Settings{Nodo: NodoLink{Key: "the-key"}}, Nodo: &NodoState{Name: "Noticias"}}
	var got map[string]any
	b, _ := json.Marshal(st)
	_ = json.Unmarshal(b, &got)
	if n, _ := got["nodo"].(map[string]any); n["name"] != "Noticias" || n["key"] != nil {
		t.Errorf("nodo: %v", got["nodo"])
	}
}
