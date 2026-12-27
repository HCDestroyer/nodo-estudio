package estudio

import (
	"bytes"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"nodo/estudio/motor"
)

// layer is the see-through page, of the size of the picture, where the graphics are drawn. The engine opens it from this
// program, at an address nobody else knows, and it hears what to draw.
type layer struct {
	key    string
	ln     net.Listener
	srv    *http.Server
	src    motor.Source
	pages  atomic.Int32
	draws  atomic.Bool // it has painted since it began to listen
	since  time.Time   // listening since
	seen   time.Time   // the last time it was listening
	was    bool        // it has listened since it was opened
	drawn  bool        // it is over the picture
	webs   map[string]motor.Source
	scene  motor.Scene // of the web pages that are on
	inside string      // what is in that scene
}

// MediaDir is where the pictures and videos of the library are.
func (s *Studio) MediaDir() string { return s.graphicsDir() }

func (s *Studio) graphicsDir() string {
	return filepath.Join(filepath.Dir(s.opt.Settings), "graficos")
}

// listenLayer starts to serve the pages that this program draws for the engine.
func (s *Studio) listenLayer() {
	l := &s.layer
	l.webs = map[string]motor.Source{}
	s.tidyMedia()
	if s.opt.UI == nil || slices.Contains(s.e.Failed, "obs-browser") {
		s.noWeb = true
		return
	}
	var err error
	if l.ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
		log.Printf("graphics: %v", err)
		s.noWeb = true
		return
	}
	l.key = random(24)
	l.srv = &http.Server{Handler: http.HandlerFunc(s.serveLayer), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = l.srv.Serve(l.ln) }()
}

// openLayer starts to draw the graphics.
func (s *Studio) openLayer() {
	if !s.noWeb {
		s.e.Do(func() { s.newLayer(); s.webGraphics() })
	}
}

// newLayer opens the page. On the engine's thread.
func (s *Studio) newLayer() {
	l := &s.layer
	l.seen, l.drawn = time.Now().Add(30*time.Second), false // the first time ever it is slow
	kind, set := webPage("http://"+l.ln.Addr().String()+"/"+l.key+"/capa.html", s.size(), "")
	set["reroute_audio"] = false
	l.src = motor.NewSource(kind, "graphics", set)
	l.src.Keep(true)
}

// closeLayer is run on the engine's thread.
func (s *Studio) closeLayer() {
	l := &s.layer
	motor.SetChannel(chGraphics, 0)
	motor.SetChannel(chWebs, 0)
	if l.srv != nil {
		_ = l.srv.Close()
	}
	if l.src != 0 {
		l.src.Keep(false)
		l.src.Release()
		l.src = 0
	}
	l.scene.Release()
	l.scene = 0
	for id, w := range l.webs {
		w.Keep(false)
		w.Release()
		delete(l.webs, id)
	}
}

// webGraphics opens the web pages of the library, which stay open to be ready, and places those that are on. On the
// engine's thread.
func (s *Studio) webGraphics() {
	l := &s.layer
	if s.noWeb {
		return
	}
	v := s.size()
	inside := ""
	type place struct {
		src motor.Source
		at  motor.Rect
	}
	var places []place
	keep := map[string]bool{}
	for _, g := range s.set.Graphics {
		if g.Kind != GraphicWeb {
			continue
		}
		id := g.ID + " " + g.URL // another address is another page
		keep[id] = true
		if l.webs[id] == 0 {
			kind, set := webPage(g.URL, v, "")
			w := motor.NewSource(kind, g.ID, set)
			w.Keep(true)
			l.webs[id] = w
		}
		if g.On {
			w, h := float64(v.Width*g.Size)/100, float64(v.Height*g.Size)/100
			at := motor.Rect{X: float32((float64(v.Width) - w) * g.X / 100), Y: float32((float64(v.Height) - h) * g.Y / 100), W: float32(w), H: float32(h)}
			places = append(places, place{l.webs[id], at})
			b, _ := json.Marshal(at)
			inside += id + string(b)
		}
	}
	if inside != l.inside {
		old := l.scene
		l.scene, l.inside = 0, inside
		if inside != "" {
			l.scene = motor.NewScene("web graphics")
			for _, p := range places {
				l.scene.Add(p.src, p.at, false)
			}
		}
		motor.SetChannel(chWebs, l.scene.Source())
		old.Release()
	}
	for id, w := range l.webs {
		if !keep[id] {
			w.Keep(false)
			w.Release()
			delete(l.webs, id)
		}
	}
}

// tendGraphics hides what was to be seen only for a while, and opens the page of the graphics again when it died. s.mu is
// held.
func (s *Studio) tendGraphics(now time.Time) {
	gone := false
	for i := range s.set.Graphics {
		g := &s.set.Graphics[i]
		if g.On && !g.Follow && g.Seconds > 0 && !(g.Kind == GraphicCanvas && g.EveryMin > 0) && now.Sub(s.shown[g.ID]) > time.Duration(g.Seconds)*time.Second {
			g.On, gone = false, true
		}
	}
	if gone {
		s.e.Do(s.webGraphics)
		s.keep()
	}
	s.tendFrame(now)
	l := &s.layer
	if s.noWeb {
		return
	}
	here := l.pages.Load() > 0
	if !here {
		l.since = time.Time{}
		l.draws.Store(false)
	} else {
		l.seen, l.was = now, true
		if l.since.IsZero() {
			l.since = now
		}
		here = l.draws.Load() || now.Sub(l.since) > 10*time.Second // the word may be lost
	}
	if here != l.drawn { // when the page dies, what is left of it is never seen over the picture
		l.drawn = here
		s.e.Do(func() {
			if here {
				motor.SetChannel(chGraphics, l.src)
			} else {
				motor.SetChannel(chGraphics, 0)
			}
		})
	}
	most := 8 * time.Second // to open for the first time, on a slow computer
	if l.was {
		most = 1500 * time.Millisecond // it was there: it died, and people see the picture without its graphics
	}
	if now.Sub(l.seen) > most {
		l.was = false
		log.Print("the page of the graphics went away: opening it again")
		s.e.Do(func() {
			l.src.Keep(false)
			l.src.Release()
			s.newLayer()
		})
	}
}

func (s *Studio) serveLayer(w http.ResponseWriter, r *http.Request) {
	path, ok := strings.CutPrefix(r.URL.Path, "/"+s.layer.key+"/")
	if !ok || r.Method != http.MethodGet || r.Host != s.layer.ln.Addr().String() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; media-src 'self'; style-src 'self' 'unsafe-inline'")
	switch {
	case path == "events" && r.URL.Query().Has("draft"):
		s.draftEvents(w, r)
	case path == "events":
		s.layerEvents(w, r)
	case path == "drafted":
		s.draftPainted(r.URL.Query())
		w.WriteHeader(http.StatusNoContent)
	case path == "painted":
		s.layer.draws.Store(true)
		w.WriteHeader(http.StatusNoContent)
	case strings.HasPrefix(path, "under/"): // the page of a design has painted it
		s.mu.Lock()
		s.frame.drawn = strings.TrimPrefix(path, "under/")
		s.tendFrame(time.Now())
		s.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	case strings.HasPrefix(path, "file/"):
		s.serveGraphicFile(w, r, strings.TrimPrefix(path, "file/"))
	case strings.HasPrefix(path, "saver/"):
		s.mu.Lock()
		var v *Saver
		if t := s.set.take(strings.TrimPrefix(path, "saver/")); t != nil {
			v = t.Saver // never changed once it is there
		}
		s.mu.Unlock()
		if v == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(v)
	case path == "capa.html" || path == "salva.html" || strings.HasPrefix(path, "assets/"):
		http.ServeFileFS(w, r, s.opt.UI, path)
	default:
		http.NotFound(w, r)
	}
}

// serveGraphicFile sends a picture or a video of the library.
func (s *Studio) serveGraphicFile(w http.ResponseWriter, r *http.Request, name string) {
	if name == "" || filepath.Base(name) != name || strings.ContainsAny(name, `/\:`) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox") // an SVG may bring scripts
	http.ServeFile(w, r, filepath.Join(s.graphicsDir(), name))
}

// layerEvents tells the page what to draw each time it changes.
func (s *Studio) layerEvents(w http.ResponseWriter, r *http.Request) {
	under := r.URL.Query().Has("under")
	if !under {
		s.layer.pages.Add(1)
		defer s.layer.pages.Add(-1)
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	c := http.NewResponseController(w)
	t := time.NewTicker(50 * time.Millisecond)
	defer t.Stop()
	var last []byte
	_, _ = w.Write([]byte("retry: 300\n\n")) // a page that lost its line calls again before it is taken for dead
	for i := 0; ; i++ {
		now := time.Now()
		s.mu.Lock()
		b, _ := json.Marshal(s.drawing(now, under))
		s.mu.Unlock()
		if !bytes.Equal(b, last) || i%100 == 0 { // now and then, to know it is still there
			last = b
			_ = c.SetWriteDeadline(now.Add(5 * time.Second))
			if _, err := w.Write([]byte("data: " + string(b) + "\n\n")); err != nil || c.Flush() != nil {
				return
			}
		}
		select {
		case <-r.Context().Done():
			return
		case <-s.stop:
			return
		case <-t.C:
		}
	}
}

// graphicsChanged leaves the graphics as the settings say. s.mu is held.
func (s *Studio) graphicsChanged() {
	s.e.Do(s.webGraphics)
	s.tendFrame(time.Now())
	s.keep()
}

// AddMedia brings files to the library, for the graphic that is being made.
func (s *Studio) AddMedia(files []string) ([]Item, error) {
	out := []Item{}
	for _, f := range files {
		it, err := media(f, s.graphicsDir())
		if err != nil {
			return out, err
		}
		out = append(out, it)
	}
	return out, nil
}

// tidyMedia deletes, when the program starts, the files of graphics that were never saved.
func (s *Studio) tidyMedia() {
	files, _ := os.ReadDir(s.graphicsDir())
	for _, f := range files {
		if !f.IsDir() && !s.inUse(f.Name()) {
			_ = os.Remove(filepath.Join(s.graphicsDir(), f.Name()))
		}
	}
}

// AddGraphic adds one to the library, turned off.
func (s *Studio) AddGraphic(g Graphic) (Graphic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.set.Graphics) >= MaxGraphics {
		return g, ErrFull
	}
	if g.Kind == GraphicWeb && s.noWeb {
		return g, ErrOpen
	}
	g.ID, g.On = random(8), false
	if err := g.check(s.graphicsDir()); err != nil {
		return g, err
	}
	s.set.Graphics = append(s.set.Graphics, g)
	s.graphicsChanged()
	return g, nil
}

// ChangeGraphic changes everything of a graphic but its kind and whether it is on.
func (s *Studio) ChangeGraphic(g Graphic) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.set.graphic(g.ID)
	if old == nil {
		return ErrNotFound
	}
	before := *old
	g.Kind, g.On = old.Kind, old.On
	g.keepScore(old)
	if err := g.check(s.graphicsDir()); err != nil {
		return err
	}
	*old = g
	s.graphicsChanged()
	s.sweep(before.media())
	return nil
}

// Play changes how the game of a scoreboard goes, or its time.
func (s *Studio) Play(id, what string, n, sec int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.set.graphic(id)
	if g == nil {
		return ErrNotFound
	}
	if err := g.play(what, n, sec, time.Now()); err != nil {
		return err
	}
	s.keep()
	return nil
}

// KeepDesign leaves a copy of a design to be used again, in any panel.
func (s *Studio) KeepDesign(g Graphic) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.set.Designs) >= maxDesigns {
		return ErrFull
	}
	if g.Kind != GraphicCanvas {
		return ErrInvalid
	}
	g.ID, g.On = random(8), false
	if err := g.check(s.graphicsDir()); err != nil {
		return err
	}
	s.set.Designs = append(slices.Clone(s.set.Designs), g)
	s.keep()
	return nil
}

// DropDesign takes out one of those that were kept. What was made from it stays.
func (s *Studio) DropDesign(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.set.Designs, func(g Graphic) bool { return g.ID == id })
	if i < 0 {
		return ErrNotFound
	}
	old := s.set.Designs[i]
	s.set.Designs = slices.Delete(slices.Clone(s.set.Designs), i, i+1)
	s.keep()
	s.sweep(old.media())
	return nil
}

// RemoveGraphic takes one out of the library.
func (s *Studio) RemoveGraphic(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.set.graphic(id)
	if g == nil {
		return ErrNotFound
	}
	old := *g
	s.set.Graphics = slices.DeleteFunc(s.set.Graphics, func(x Graphic) bool { return x.ID == id })
	s.graphicsChanged()
	s.sweep(old.media())
	return nil
}

// ShowGraphic turns one on or off.
func (s *Studio) ShowGraphic(id string, on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.set.graphic(id)
	if g == nil {
		return ErrNotFound
	}
	s.set.show(g, on)
	s.shown[id] = time.Now()
	s.graphicsChanged()
	return nil
}

// sweep deletes the files that nothing uses any more. s.mu is held.
func (s *Studio) sweep(items []Item) {
	for _, it := range items {
		if s.inUse(it.File) || filepath.Base(it.File) != it.File {
			continue
		}
		go func(p string) { // the page may still have it open
			for range 20 {
				if err := os.Remove(p); err == nil || os.IsNotExist(err) {
					return
				}
				time.Sleep(time.Second)
			}
		}(filepath.Join(s.graphicsDir(), it.File))
	}
}
