package estudio

import (
	"bytes"
	"encoding/json"
	"image"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"nodo/estudio/motor"
)

// The window of this computer does not know how to draw a graphic: the engine draws it, with the same page that goes on
// air, and sends the picture. So what is seen while it is made is what the audience will see.

// Draft is what the window wants to see drawn, apart from the air.
type Draft struct {
	N     int             `json:"n"`
	Way   string          `json:"way"` // one: a graphic that is being made. still: some of them, as they are. many: small ones, 4 by 4
	Cells json.RawMessage `json:"cells"`
}

// Drawn is a picture for the window, with what is see-through in it.
type Drawn struct {
	N       int
	Box     []float64 // where the graphic is, in parts of a hundred
	Picture *image.RGBA
}

const draftEvery = 66 * time.Millisecond // what moves is seen so often

// drafts is what is being drawn for the window: a draft, or the page of a scene that is being used. s.mu is held.
type drafts struct {
	src     motor.Source // the page of the drafts
	want    Draft
	wake    chan struct{} // closed when want changes
	painted int           // the last one that the page says it has drawn
	box     []float64

	page  string // the scene whose page is being used, or whose inputs are being moved
	try   motor.Scene
	tried mixed
	stop  chan struct{}
	pics  chan Drawn
	given Drawn
}

func (s *Studio) pictures() <-chan Drawn { return s.draft.pics }

// SetDraft says what to draw. Without cells there is nothing more to draw.
func (s *Studio) SetDraft(d Draft) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(d.Cells) > 4<<20 || !strings.Contains(" one still many ", " "+d.Way+" ") && len(d.Cells) > 0 {
		return ErrInvalid
	}
	k := &s.draft
	if len(d.Cells) == 0 {
		s.endDraft()
		return nil
	}
	if s.noWeb {
		return errUnknown
	}
	k.want = d
	if k.wake != nil {
		close(k.wake)
	}
	k.wake = make(chan struct{})
	if k.src == 0 {
		v := s.size()
		v.Width, v.Height, v.FPS = lookW, lookH, 30
		kind, set := webPage("http://"+s.layer.ln.Addr().String()+"/"+s.layer.key+"/capa.html?draft", v, "")
		set["reroute_audio"] = false
		s.e.Do(func() {
			k.src = motor.NewSource(kind, "draft", set)
			k.src.Keep(true)
		})
	}
	s.lookAt(k.src, motor.Glass)
	return nil
}

// endDraft is run with s.mu held.
func (s *Studio) endDraft() {
	k := &s.draft
	s.lookAt(0, motor.White)
	if k.src != 0 {
		src := k.src
		k.src = 0
		s.e.Do(func() {
			src.Keep(false)
			src.Release()
		})
	}
	k.want, k.painted, k.box, k.given = Draft{}, 0, nil, Drawn{}
}

// UsePage gives the picture of the page of a scene, for the person to use it. Without id, no more.
func (s *Studio) UsePage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" {
		if s.draft.page != "" {
			if src, err := s.page(s.draft.page); err == nil {
				src.Focus(false)
			}
			s.lookAt(0, motor.White)
		}
		return nil
	}
	src, err := s.page(id)
	if err != nil {
		return err
	}
	s.lookAt(src, motor.White)
	s.draft.page = id
	return nil
}

// lookAt chooses what is sent to the window, and keeps asking for it. s.mu is held.
func (s *Studio) lookAt(src motor.Source, back motor.Back) {
	k, glass := &s.draft, back == motor.Glass
	if src != 0 && glass && k.stop != nil && k.page == "" {
		return // it is looked at already
	}
	k.page = ""
	if k.stop != nil {
		close(k.stop)
		k.stop = nil
	}
	if k.try != 0 && src != k.try.Source() {
		s.e.Do(s.forgetTry)
	}
	if src == 0 {
		s.e.Look(0, 0, 0, motor.Glass, nil)
		return
	}
	stop := make(chan struct{})
	k.stop = stop
	s.e.Look(src, lookW, lookH, back, func(m *image.RGBA) { go s.give(m, stop) })
	every := draftEvery
	if k.try != 0 {
		every /= 2 // it follows the hand
	}
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-s.stop:
				return
			case <-t.C:
			}
			s.mu.Lock()
			// What stays still is asked for until it comes.
			still := glass && (k.painted != k.want.N || k.want.Way != "one" && k.given.N == k.want.N)
			s.mu.Unlock()
			if !still {
				s.e.LookNow()
			}
		}
	}()
}

// marked says whether a picture is of the drawing n: the page paints a corner with its number (Mark, in ui/draft.tsx). It
// leaves the corner as what is next to it.
func marked(m *image.RGBA, n int) bool {
	const side = 4
	p := m.PixOffset(1, 1)
	for i := range 3 {
		if d := int(m.Pix[p+i]) - (n>>(3*i)&7)*36; d < -12 || d > 12 {
			return false
		}
	}
	if m.Pix[p+3] != 255 {
		return false
	}
	for y := range side {
		o := m.PixOffset(0, y)
		for x := range side {
			copy(m.Pix[o+x*4:o+x*4+4], m.Pix[o+side*4:o+side*4+4])
		}
	}
	return true
}

// give leaves a picture for the window: only the last one matters.
func (s *Studio) give(m *image.RGBA, stop chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := &s.draft
	if k.stop != stop {
		return
	}
	if k.page == "" && !marked(m, k.painted) {
		return // a drawing of before: the page is still sending this one
	}
	d := Drawn{N: k.painted, Box: k.box, Picture: m}
	if k.given.Picture != nil && k.given.N == d.N && bytes.Equal(k.given.Picture.Pix, m.Pix) {
		return
	}
	k.given = d
	select {
	case <-k.pics:
	default:
	}
	k.pics <- d
}

// draftEvents tells the page of the drafts what to draw.
func (s *Studio) draftEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	c := http.NewResponseController(w)
	for {
		s.mu.Lock()
		b, err := json.Marshal(s.draft.want)
		wake := s.draft.wake
		s.mu.Unlock()
		if err != nil {
			log.Printf("draft: %v", err)
			return
		}
		_ = c.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if _, err := w.Write([]byte("data: " + string(b) + "\n\n")); err != nil || c.Flush() != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-s.stop:
			return
		case <-wake:
		}
	}
}

// draftPainted is told by the page: which one it has drawn, and where the graphic is.
func (s *Studio) draftPainted(q url.Values) {
	n, err := strconv.Atoi(q.Get("n"))
	if err != nil {
		return
	}
	var box []float64
	for _, f := range strings.Split(q.Get("box"), ",") {
		if v, err := strconv.ParseFloat(f, 64); err == nil {
			box = append(box, v)
		}
	}
	if len(box) != 4 {
		box = nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.draft.painted, s.draft.box = n, box
}

// quiet stops drawing for a window that is not there any more.
func (s *Studio) quiet() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.endDraft()
}
