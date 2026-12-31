package estudio

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"nodo/estudio/mixer"
)

const cookieName = "nodo_estudio"

// Desk is what the window does for the page: Windows' own dialogs and the monitors.
type Desk interface {
	PickFile(kind string) []string // image, video, logo, ads or folder
	Quit()
	Open(path string)
	Place(monitors map[string]Spot)
}

// Spot is where a monitor goes, in pixels of the window.
type Spot struct {
	X, Y, W, H int
	Holes      []Spot // what is over it, from its corner: there it is not drawn
}

// Server is the page and its API. The one of this computer can do everything; the phone's, only run the program.
type Server struct {
	pages  atomic.Int32 // that are open and listening
	loose  atomic.Bool  // the window lost its page for good
	s      *Studio
	ui     fs.FS
	desk   Desk
	key    string
	ses    string
	phone  bool
	remote *Remote
}

// NewServer serves the page for the window of this computer.
func NewServer(s *Studio, ui fs.FS, desk Desk) *Server {
	return &Server{s: s, ui: ui, desk: desk, key: word(), ses: word(), remote: &Remote{s: s, ui: ui}}
}

// Word is one that nobody can guess.
func Word() string { return word() }

func word() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Enter is the first address of a server that listens at addr: it carries the key, and the cookie it leaves opens the rest.
func (v *Server) Enter(addr string) string { return "http://" + addr + "/enter?k=" + v.key }

// window is what does things in Windows for the page, or nil when there is no such window.
func (v *Server) window() Desk {
	if v.loose.Load() {
		return nil
	}
	return v.desk
}

// Loose leaves the page to a browser: from now on it draws the monitors itself.
func (v *Server) Loose() { v.loose.Store(true) }

// Watched is whether a page is open: the window reloads its own when it dies.
func (v *Server) Watched() bool { return v.pages.Load() > 0 }

// Close ends the phone's page.
func (v *Server) Close() { v.remote.set(false) }

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// here says whether a request comes by this server's own address: another name may point at it.
func (v *Server) here(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if v.phone {
		return err == nil && net.ParseIP(h) != nil
	}
	return err == nil && (h == "127.0.0.1" || h == "localhost")
}

func fromPage(r *http.Request) bool {
	u, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && u.Host == r.Host
}

func (v *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
	if !v.here(r.Host) || r.Method != http.MethodGet && !fromPage(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.URL.Path == "/enter" {
		if !same(r.URL.Query().Get("k"), v.key) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: v.ses, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		to := "/"
		if v.phone {
			to = "/#mando"
		}
		http.Redirect(w, r, to, http.StatusSeeOther)
		return
	}
	if c, err := r.Cookie(cookieName); err != nil || !same(c.Value, v.ses) {
		http.Error(w, "open it from Nodo Estudio", http.StatusUnauthorized)
		return
	}
	switch r.Method + " " + r.URL.Path {
	case "GET /api/events":
		v.events(w, r)
	case "GET /api/sheet.jpg":
		b := v.s.Sheet()
		if b == nil {
			http.NotFound(w, r)
			return
		}
		h.Set("Content-Type", "image/jpeg")
		h.Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	case "GET /api/page.jpg":
		if v.phone {
			http.NotFound(w, r)
			return
		}
		b, err := v.s.PagePicture(r.URL.Query().Get("id"))
		if err == errNoPicture {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if err != nil {
			http.NotFound(w, r)
			return
		}
		h.Set("Content-Type", "image/jpeg")
		h.Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	case "GET /api/stats":
		if v.phone {
			http.NotFound(w, r)
			return
		}
		answer(w, v.s.Stats(), nil)
	case "GET /api/devices":
		if v.phone {
			http.NotFound(w, r)
			return
		}
		answer(w, v.s.Devices(), nil)
	case "POST /api/do":
		var d deed
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&d); err != nil {
			http.Error(w, "invalid", http.StatusBadRequest)
			return
		}
		out, err := v.do(d)
		answer(w, out, err)
	default:
		if name, ok := strings.CutPrefix(r.URL.Path, "/api/file/"); ok && r.Method == http.MethodGet && !v.phone {
			v.s.serveGraphicFile(w, r, name)
			return
		}
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		http.FileServerFS(v.ui).ServeHTTP(w, r)
	}
}

func answer(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		v = map[string]string{"error": err.Error()}
	}
	_ = json.NewEncoder(w).Encode(v)
}

// deed is something the page asks for.
type deed struct {
	Do       string          `json:"do"`
	ID       string          `json:"id"`
	Cut      bool            `json:"cut"`
	On       bool            `json:"on"`
	Kind     string          `json:"kind"`
	IDs      []string        `json:"ids"`
	Groups   []GroupChange   `json:"groups"`
	Files    []string        `json:"files"`
	Take     Take            `json:"take"`
	Replay   Replay          `json:"replay"`
	Last     int             `json:"last"`
	Speed    int             `json:"speed"`
	N        int             `json:"n"`
	Setup    *Setup          `json:"setup"`
	Prompter Prompter        `json:"prompter"`
	Ears     Ears            `json:"ears"`
	Space    Space           `json:"space"`
	Sec      int             `json:"sec"`
	Buttons  []Button        `json:"buttons"`
	URL      string          `json:"url"`
	Mic      Mic             `json:"mic"`
	Output   Output          `json:"output"`
	Auto     Auto            `json:"auto"`
	Graphic  Graphic         `json:"graphic"`
	FadeMs   *int            `json:"fadeMs"`
	Name     *string         `json:"name"`
	Text     string          `json:"text"`
	More     string          `json:"more"`
	Input    int             `json:"input"`
	How      string          `json:"how"`
	DB       *float64        `json:"db"`
	Key      *string         `json:"key"`
	Touches  []Touch         `json:"touches"`
	Places   []Place         `json:"places"`
	Back     string          `json:"back"`
	Blend    float64         `json:"blend"`
	Style    Style           `json:"style"`
	Draft    Draft           `json:"draft"`
	Monitors map[string]Spot `json:"monitors"`
	Nodo     NodoChange      `json:"nodo"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

var errUnknown = errors.New("unknown")

func (v *Server) do(d deed) (any, error) {
	s := v.s
	switch d.Do { // what the phone can do too
	case "prepare":
		return nil, s.Prepare(d.ID)
	case "go":
		return nil, s.Go(d.ID, d.Cut)
	case "over":
		if v.phone {
			d.Name = nil
		}
		s.Over(d.FadeMs, d.Name)
		return nil, nil
	case "showGraphic":
		return nil, s.ShowGraphic(d.ID, d.On)
	case "pilot":
		return nil, s.Pilot(d.Kind)
	case "pilotNext":
		s.PilotNext()
		return nil, nil
	case "pilotOn":
		s.PilotOn()
		return nil, nil
	case "deskPilot":
		return nil, s.DeskPilot(d.Kind)
	case "playAds":
		return nil, s.PlayAds(d.On)
	case "play":
		return nil, s.Play(d.ID, d.Kind, d.N, d.Sec)
	case "now":
		return time.Now().UnixMilli(), nil
	case "prompt":
		return nil, s.Prompt(d.Kind, d.N)
	case "press":
		return nil, s.Press(d.ID)
	case "again":
		return nil, s.Again(d.ID, d.Last, d.Speed)
	case "playClip":
		return nil, s.PlayClip(d.ID, d.Last, d.Speed)
	case "stopReplay":
		s.StopReplay()
		return nil, nil
	case "mix":
		return nil, s.Mix(d.Text, d.Input)
	case "mixSound":
		return nil, s.MixSound(d.Input, d.How, d.DB)
	case "mixStill":
		if d.Text != mixer.Load {
			return nil, s.MixStill(d.Text, d.Input, d.On)
		}
		if !v.phone && len(d.Files) == 1 && d.Name != nil { // the phone does not say which files of this computer are opened
			return nil, s.LoadStill(d.Files[0], *d.Name, d.Kind, d.N)
		}
		return nil, ErrInvalid
	}
	if v.phone {
		return nil, errUnknown
	}
	switch d.Do {
	case "addTake":
		return s.AddTake(d.Take)
	case "changeTake":
		return nil, s.ChangeTake(d.Take)
	case "removeTake":
		return nil, s.RemoveTake(d.ID)
	case "newPanel":
		return nil, s.NewPanel(d.Text, d.On, d.Setup)
	case "openPanel":
		return nil, s.OpenPanel(d.ID)
	case "removePanel":
		return nil, s.RemovePanel(d.ID)
	case "setAuto":
		return nil, s.SetAuto(d.Auto)
	case "order":
		return nil, s.Order(d.IDs)
	case "groups":
		return nil, s.SetGroups(d.Groups)
	case "gather":
		return nil, s.Gather(d.IDs, d.Text)
	case "addMic":
		return s.AddMic(d.Mic)
	case "changeMic":
		return nil, s.ChangeMic(d.Mic)
	case "setEars":
		return nil, s.SetEars(d.Ears)
	case "setSpace":
		s.SetSpace(d.Space)
		return nil, nil
	case "listen":
		return nil, s.Listen(d.ID, d.On)
	case "removeMic":
		return nil, s.RemoveMic(d.ID)
	case "setPrompter":
		s.SetPrompter(d.Prompter)
		return nil, nil
	case "setButtons":
		return nil, s.SetButtons(d.Buttons, d.URL)
	case "reelButtons":
		b, base, err := ReelButtons(d.URL)
		return map[string]any{"buttons": b, "reel": base}, err
	case "setReplay":
		return nil, s.SetReplay(d.Replay)
	case "keepClip":
		file, err := s.KeepClip(d.ID)
		return map[string]string{"file": file}, err
	case "draft":
		return nil, s.SetDraft(d.Draft)
	case "saveStyle":
		return s.SaveStyle(d.Style)
	case "dropStyle":
		s.DropStyle(d.ID)
		return nil, nil
	case "setPlaces":
		return nil, s.SetPlaces(d.ID, d.IDs, d.Places, d.Back, d.Blend)
	case "fit":
		return nil, s.SetFit(d.How)
	case "tryPlaces":
		return nil, s.TryPlaces(d.ID, d.IDs, d.Places, d.Back, d.Blend)
	case "usePage":
		return nil, s.UsePage(d.ID)
	case "touchPage":
		return nil, s.TouchPage(d.ID, d.Touches)
	case "media":
		return s.AddMedia(d.Files)
	case "stopMedia":
		s.StopMaking()
		return nil, nil
	case "closing":
		s.AskClose(false)
		if w := v.window(); d.On && w != nil {
			w.Quit()
		}
		return nil, nil
	case "addGraphic":
		return s.AddGraphic(d.Graphic)
	case "changeGraphic":
		return nil, s.ChangeGraphic(d.Graphic)
	case "removeGraphic":
		return nil, s.RemoveGraphic(d.ID)
	case "keepDesign":
		return nil, s.KeepDesign(d.Graphic)
	case "dropDesign":
		return nil, s.DropDesign(d.ID)
	case "output":
		return nil, s.SetOutput(d.Output)
	case "nodoPair":
		return nil, s.PairNodo(d.Text)
	case "nodoDrop":
		return nil, s.DropNodo()
	case "nodoAlone":
		s.NodoAlone(d.On)
		return nil, nil
	case "nodoWords":
		return nil, s.NodoWords(d.Text, d.More)
	case "nodoTarget":
		return nil, s.NodoTarget(d.ID, d.On)
	case "nodoSign":
		return nil, s.SignNodo(d.Text, d.More, deref(d.Key), deref(d.Name))
	case "nodoUse":
		return nil, s.NodoUse(d.ID)
	case "nodoNew":
		return nil, s.NodoNew(d.Text, d.ID)
	case "nodoRun":
		return nil, s.NodoRun(d.On)
	case "nodoSet":
		return nil, s.NodoSet(d.Nodo)
	case "nodoClip":
		if len(d.Files) != 1 {
			return nil, ErrInvalid
		}
		return nil, s.NodoClip(d.Files[0])
	case "nodoServer":
		return nil, s.NodoServer(d.ID, d.Kind, d.Text, d.More, d.Key)
	case "nodoServerOut":
		return nil, s.NodoServerOut(d.ID)
	case "check":
		s.Check()
		return nil, nil
	case "startAir":
		return nil, s.StartAir()
	case "stopAir":
		s.StopAir()
		return nil, nil
	case "startRecording":
		return nil, s.StartRecording()
	case "stopRecording":
		return map[string]string{"file": s.StopRecording()}, nil
	case "comeBack":
		return nil, s.ComeBack()
	case "leaveCut":
		s.LeaveCut()
		return nil, nil
	case "dismiss":
		s.Dismiss()
		return nil, nil
	case "remote":
		return v.remote.set(d.On)
	case "phone":
		return s.phoneLink(d.ID)
	case "pick":
		w := v.window()
		if w == nil {
			return nil, errUnknown
		}
		return map[string][]string{"paths": w.PickFile(d.Kind)}, nil
	case "openFolder":
		if w := v.window(); w != nil {
			w.Open(s.State().Folder)
		}
		return nil, nil
	case "openWindows": // the page of the settings of Windows where something is put right
		page, ok := map[string]string{"power": "powersleep", "updates": "windowsupdate", "data": "network-status"}[d.ID]
		if !ok {
			return nil, errUnknown
		}
		if w := v.window(); w != nil {
			w.Open("ms-settings:" + page)
		}
		return nil, nil
	case "openNodo":
		n := s.nodo.state()
		if n == nil {
			return nil, errUnknown
		}
		if w := v.window(); w != nil {
			w.Open(n.Server + "/#/restream/destinations") // http or https: parseNodo takes nothing else
		}
		return nil, nil
	case "openLicences":
		f := filepath.Join(v.s.opt.Root, "LICENCIAS.txt")
		if _, err := os.Stat(f); err != nil { // a program built by hand
			return nil, errUnknown
		}
		if w := v.window(); w != nil {
			w.Open(f)
		}
		return nil, nil
	case "monitors":
		if w := v.window(); w != nil {
			w.Place(d.Monitors)
		}
		return nil, nil
	}
	return nil, errUnknown
}

// events sends the state when it changes and the sound levels ten times a second. When these stop changing it goes on for a
// while, until the meters of the page have fallen, and then only now and then, to know the page is still there.
func (v *Server) events(w http.ResponseWriter, r *http.Request) {
	v.pages.Add(1)
	defer v.pages.Add(-1)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	c := http.NewResponseController(w)
	send := func(name string, b []byte) bool {
		_ = c.SetWriteDeadline(time.Now().Add(10 * time.Second))
		_, err := w.Write([]byte("event: " + name + "\ndata: " + string(b) + "\n\n"))
		return err == nil && c.Flush() == nil
	}
	_, _ = w.Write([]byte("retry: 500\n\n"))
	var last, heard []byte
	same := 0
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for i := 0; ; i++ {
		if i%2 == 0 {
			st := v.s.State()
			st.Native = v.window() != nil
			if v.phone {
				st = st.forPhone()
			}
			b, err := json.Marshal(st)
			if err != nil {
				return
			}
			if !bytes.Equal(b, last) {
				if !send("state", b) {
					return
				}
				last = b
			}
		}
		if i%2 == 1 && v.s.easy.Load() { // on a computer short of strength the meters move five times a second
			if !v.rest(r, t) {
				return
			}
			continue
		}
		b, _ := json.Marshal(v.s.Levels())
		if same++; !bytes.Equal(b, heard) {
			same, heard = 0, b
		}
		if (same < levelsFall || same%10 == 0) && !send("levels", b) {
			return
		}
		if !v.rest(r, t) {
			return
		}
	}
}

// rest waits for the next turn; false when there is nobody to send to any more.
func (v *Server) rest(r *http.Request, t *time.Ticker) bool {
	select {
	case <-r.Context().Done():
		return false
	case <-v.s.stop:
		return false
	case <-t.C:
		return true
	}
}

// forPhone leaves out what only this computer should know: the address with its keys, files and devices.
func (s State) forPhone() State {
	s.Output = Output{Off: []string{}}
	s.Closing, s.Nodo = false, nil
	s.Folder, s.Networks, s.Review = "", []Network{}, Review{}
	if s.Recording != nil {
		s.Recording = &RecState{Since: s.Recording.Since}
	}
	for i := range s.Takes {
		t := &s.Takes[i]
		t.Key, t.File, t.Device, t.URL, t.Port = "", "", "", "", 0
		if t.Mixer != nil {
			t.Mixer = &Mixer{By: t.Mixer.By, Names: t.Mixer.Names}
		}
	}
	s.Reel = ""
	for i, b := range s.Buttons { // what they do stays here
		s.Buttons[i] = Button{ID: b.ID, Name: b.Name, Color: b.Color, Steps: []Step{}}
	}
	for i, g := range s.Graphics {
		s.Graphics[i] = Graphic{ID: g.ID, Name: g.Name, Kind: g.Kind, On: g.On, Items: []Item{}, Score: g.Score, Watch: g.Watch, Pages: g.Pages, Page: g.Page}
	}
	for i := range s.Mics {
		s.Mics[i].Device = ""
	}
	return s
}

// Remote is the page for a phone on the same network. It is off until someone asks for it.
type Remote struct {
	s   *Studio
	ui  fs.FS
	mu  sync.Mutex
	srv *http.Server
	url string
}

func (m *Remote) set(on bool) (map[string]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if on == (m.srv != nil) {
		return map[string]string{"url": m.url}, nil
	}
	if !on {
		_ = m.srv.Close()
		m.srv, m.url = nil, ""
		return map[string]string{"url": ""}, nil
	}
	ip := lan()
	if ip == "" {
		return nil, ErrNoWay
	}
	ln, err := net.Listen("tcp4", ":9709")
	if err != nil {
		if ln, err = net.Listen("tcp4", ":0"); err != nil {
			return nil, ErrOpen
		}
	}
	v := &Server{s: m.s, ui: m.ui, key: word()[:24], ses: word(), phone: true}
	m.srv = &http.Server{Handler: v, ReadHeaderTimeout: 10 * time.Second}
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	m.url = v.Enter(net.JoinHostPort(ip, port))
	go func(srv *http.Server) { _ = srv.Serve(ln) }(m.srv)
	return map[string]string{"url": m.url}, nil
}

// lan is the address of this computer that phones of the same network reach.
func lan() string {
	ways, _ := networks(Output{})
	for _, n := range ways {
		if n.Kind != "mobile" {
			return n.Key
		}
	}
	return ""
}

// phoneLink is what a phone needs to be a camera: the address, and a link that sets its app up by itself.
func (s *Studio) phoneLink(id string) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.set.take(id)
	if t == nil || t.Kind != KindPhone {
		return nil, ErrNotFound
	}
	ip := s.opt.Phones
	if ip == "" {
		ip = lan()
	}
	if ip == "" {
		return nil, ErrNoWay
	}
	return phoneSetup(ip, *t), nil
}

func phoneSetup(ip string, t Take) map[string]string {
	u := "srt://" + net.JoinHostPort(ip, itoa(t.Port)) + "?passphrase=" + t.Key
	type m = map[string]any
	b, _ := json.Marshal(m{"streams": []m{{"name": "Nodo Estudio: " + t.Name, "url": u, "selected": true,
		"video": m{"resolution": "1920x1080", "fps": 30, "bitrate": 8000000, "codec": "H.264/AVC", "bFrames": false, "maxKeyFrameInterval": 2},
		"audio": m{"codec": "AAC", "bitrate": 128000},
		"srt":   m{"latency": phoneLatency, "adaptiveBitrateEnabled": true, "implementation": "Official"}}}})
	return map[string]string{"url": u, "link": "moblin://?" + strings.ReplaceAll(url.QueryEscape(string(b)), "+", "%20")}
}
