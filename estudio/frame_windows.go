package estudio

import (
	"encoding/json"
	"hash/crc32"
	"log"
	"strconv"
	"time"

	"nodo/estudio/motor"
)

// framing is the program inside a design: the program shrinks and what the design has under it is seen around. That page is
// open only meanwhile, and the program never waits for it: without the page, the program stays whole.
type framing struct {
	src    motor.Source // the page of what goes under
	item   motor.Item
	opened time.Time
	drawn  string // what that page has painted
	want   string // what it has to paint
	in     bool   // the program is shrunk
	left   time.Time
	at     motor.Rect // where the program is, in percent
}

const moveMs = 700

// tendFrame leaves the program inside the design that is on, or whole. s.mu is held.
func (s *Studio) tendFrame(now time.Time) {
	f := &s.frame
	g := s.set.framed(now, s.shown)
	if g == nil {
		f.want = ""
		if z, ok := s.hole(); ok { // a page of ReelStore has a hole for the program
			at := motor.Rect{X: float32(z.X), Y: float32(z.Y), W: float32(z.W), H: float32(z.H)}
			if !f.in || f.at != at {
				s.moveInto(at, true)
			}
			if f.src != 0 && now.Sub(f.opened) > 2*time.Second {
				s.e.Do(s.closeFrame)
			}
			return
		}
		if f.in {
			f.in, f.left = false, now
			s.e.Move(s.stage.program, s.whole(), false, moveMs)
		}
		if f.src != 0 && now.Sub(f.left) > 2*time.Second && now.Sub(f.opened) > 2*time.Second {
			s.e.Do(s.closeFrame)
		}
		return
	}
	if s.noWeb {
		return
	}
	b, _ := json.Marshal(g.Layers)
	f.want = g.ID + "-" + strconv.FormatUint(uint64(crc32.ChecksumIEEE(b)), 36)
	if f.src == 0 {
		f.opened, f.drawn = now, ""
		s.e.Do(func() {
			v := s.size()
			kind, set := webPage("http://"+s.layer.ln.Addr().String()+"/"+s.layer.key+"/capa.html?under", v, "")
			set["reroute_audio"], set["fps"] = false, min(30, v.FPS)
			f.src = motor.NewSource(kind, "under", set)
			f.src.Keep(true)
			f.item = s.stage.scene.Add(f.src, motor.Rect{W: float32(v.Width), H: float32(v.Height)}, false)
			f.item.ToBottom()
		})
	}
	if f.drawn != f.want {
		if !f.in && now.Sub(f.opened) > 20*time.Second {
			log.Print("the page of a design does not draw: opening it again")
			s.e.Do(s.closeFrame)
		}
		return
	}
	l := g.program()
	at := motor.Rect{X: float32(l.X), Y: float32(l.Y), W: float32(l.W), H: float32(l.H)}
	fill := l.Fit == "cover"
	if !fill { // the program is as wide as it is high, in percent
		side := min(at.W, at.H)
		at = motor.Rect{X: at.X + (at.W-side)/2, Y: at.Y + (at.H-side)/2, W: side, H: side}
	}
	if !f.in || f.at != at {
		s.moveInto(at, fill)
	}
}

func (s *Studio) moveInto(at motor.Rect, fill bool) {
	s.frame.in, s.frame.at = true, at
	v := s.size()
	w, h := float32(v.Width)/100, float32(v.Height)/100
	s.e.Move(s.stage.program, motor.Rect{X: at.X * w, Y: at.Y * h, W: at.W * w, H: at.H * h}, fill, moveMs)
}

func (s *Studio) whole() motor.Rect {
	return motor.Rect{W: float32(s.size().Width), H: float32(s.size().Height)}
}

// closeFrame is run on the engine's thread.
func (s *Studio) closeFrame() {
	if f := &s.frame; f.src != 0 {
		f.item.Remove()
		f.src.Keep(false)
		f.src.Release()
		f.src, f.item, f.drawn = 0, 0, ""
	}
}

// stage is the scene that is on air: the program and, while a design holds it, what goes under it.
type stage struct {
	scene   motor.Scene
	program motor.Item
}

func (s *Studio) openStage() {
	s.stage.scene = motor.NewScene("program")
	s.stage.program = s.stage.scene.Add(s.fade.Source, s.whole(), false)
	motor.SetChannel(chProgram, s.stage.scene.Source())
}

func (s *Studio) closeStage() {
	s.closeFrame()
	s.stage.scene.Release()
	s.stage = stage{}
}

// Drawing is what the pages over and under the program have to draw.
type Drawing struct {
	Graphics []Graphic   `json:"graphics"`
	Frame    *[4]float32 `json:"frame"` // where the program is, in percent, when it is not whole
	Want     string      `json:"want"`  // what the page under says when it has painted
	MoveMs   int         `json:"moveMs"`
}

// drawing is what there is to draw now. s.mu is held.
func (s *Studio) drawing(now time.Time, under bool) Drawing {
	d := Drawing{Graphics: []Graphic{}, MoveMs: moveMs}
	f := &s.frame
	g := s.set.framed(now, s.shown)
	if under {
		if g != nil {
			d.Graphics, d.Want = append(d.Graphics, *g), f.want
		}
		return d
	}
	for _, x := range s.set.drawn(now, s.aired, s.desk.chosen(), s.shown) {
		if x.Kind == GraphicCanvas && (x.program() != nil && (!f.in || g == nil || g.ID != x.ID) || !x.turn(now, s.shown[x.ID])) {
			continue
		}
		d.Graphics = append(d.Graphics, x)
	}
	d.Graphics = append(d.Graphics, s.replayTag()...)
	if f.in {
		d.Frame = &[4]float32{f.at.X, f.at.Y, f.at.W, f.at.H}
	}
	return d
}
