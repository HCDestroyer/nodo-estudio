package estudio

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"time"
	"unicode/utf8"

	"nodo/estudio/motor"
)

// Size of the picture of a page that is being used.
const lookW, lookH = 1280, 720

// DrawnW and DrawnH are the size of what is drawn for the window.
const DrawnW, DrawnH = lookW, lookH

// lookFor is how long a page is still drawn after the last time someone asked for it.
const lookFor = 3 * time.Second

// Touch is something the person does in a page.
type Touch struct {
	Kind   string  `json:"kind"` // move, down, up, wheel, leave, key, keyup, focus, blur, reload or home
	X      float64 `json:"x"`    // 0 to 1
	Y      float64 `json:"y"`
	DX     int     `json:"dx"`
	DY     int     `json:"dy"`
	Clicks int     `json:"clicks"`
	Code   int     `json:"code"` // the key, as Windows names it
	Text   string  `json:"text"`
	Shift  bool    `json:"shift"`
	Ctrl   bool    `json:"ctrl"`
	Alt    bool    `json:"alt"`
	Held   bool    `json:"held"` // the button is down while it moves
}

// using is the page someone is using.
type using struct {
	id   string
	src  motor.Source
	last time.Time
	pics chan *image.RGBA
}

var (
	errNotPage   = errors.New("not a page")
	errNoPicture = errors.New("no picture yet")
)

// page gives the source of a web take. s.mu is held.
func (s *Studio) page(id string) (motor.Source, error) {
	t, o := s.set.take(id), s.open[id]
	if t == nil || o == nil {
		return 0, ErrNotFound
	}
	if t.Kind != KindWeb || o.src == 0 {
		return 0, errNotPage
	}
	return o.src, nil
}

// PagePicture draws the page of a take, large, as it is now.
func (s *Studio) PagePicture(id string) ([]byte, error) {
	s.mu.Lock()
	src, err := s.page(id)
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	if s.using.src != src {
		pics := make(chan *image.RGBA, 1)
		s.e.Look(src, lookW, lookH, motor.White, func(m *image.RGBA) {
			select {
			case <-pics:
			default:
			}
			pics <- m
		})
		s.using = using{id: id, src: src, pics: pics}
	}
	s.using.last = time.Now()
	pics := s.using.pics
	s.mu.Unlock()
	s.e.LookNow()
	select {
	case m := <-pics:
		var b bytes.Buffer
		err := jpeg.Encode(&b, m, &jpeg.Options{Quality: 80})
		return b.Bytes(), err
	case <-time.After(time.Second):
		return nil, errNoPicture
	}
}

// endUse stops drawing a page nobody looks at, or that is about to close. s.mu is held.
func (s *Studio) endUse(now bool) {
	if s.using.src != 0 && (now || time.Since(s.using.last) > lookFor) {
		s.using.src.Focus(false)
		s.e.Look(0, 0, 0, motor.Glass, nil)
		s.using = using{}
	}
}

// TouchPage does in a page what the person did over its picture, in order.
func (s *Studio) TouchPage(id string, all []Touch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	src, err := s.page(id)
	if err != nil {
		return err
	}
	w, h := src.Size()
	for _, t := range all {
		x, y := int(min(1, max(0, t.X))*float64(w)), int(min(1, max(0, t.Y))*float64(h))
		mods := 0
		for on, m := range map[int]bool{motor.HoldShift: t.Shift, motor.HoldCtrl: t.Ctrl, motor.HoldAlt: t.Alt, motor.HoldLeft: t.Held} {
			if m {
				mods |= on
			}
		}
		switch t.Kind {
		case "move", "leave":
			src.MouseMove(x, y, mods, t.Kind == "leave")
		case "down", "up":
			src.MousePress(x, y, mods|motor.HoldLeft, t.Kind == "up", min(3, max(1, t.Clicks)))
		case "wheel":
			src.Wheel(x, y, mods, min(2000, max(-2000, t.DX)), min(2000, max(-2000, t.DY)))
		case "focus", "blur":
			src.Focus(t.Kind == "focus")
		case "key", "keyup":
			if t.Code < 0 || t.Code > 255 || utf8.RuneCountInString(t.Text) > 1 {
				return errUnknown
			}
			src.Key(t.Code, t.Text, mods, t.Kind == "keyup")
		case "reload":
			s.e.Do(func() { src.Press("refreshnocache") })
		case "home": // the engine only opens the address again when something of it changes
			take := s.set.take(id)
			s.again = !s.again
			_, set := s.webTake(*take)
			s.e.Do(func() { src.Update(set) })
		default:
			return errUnknown
		}
	}
	return nil
}

// webTake is the page of a take. With zoom, the page believes that its window is larger or smaller.
func (s *Studio) webTake(t Take) (string, motor.Settings) {
	v := s.size()
	if t.Zoom != 0 {
		v.Width, v.Height = v.Width*100/t.Zoom, v.Height*100/t.Zoom
	}
	css := ""
	if s.again {
		css = " "
	}
	return webPage(t.URL, v, css)
}
