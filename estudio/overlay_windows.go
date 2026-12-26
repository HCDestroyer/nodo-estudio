package estudio

import (
	"time"

	"nodo/estudio/motor"
)

// overlay is something drawn over the program.
type overlay struct {
	scene motor.Scene
	srcs  []motor.Source
	said  string // what it says now, to draw it again only when it changes
}

func (o *overlay) close() {
	o.scene.Release()
	for _, s := range o.srcs {
		s.Release()
	}
	*o = overlay{}
}

// textSource makes white (or other) letters. Colours are in the engine's order: blue, green, red.
func textSource(s string, size int, bgr int, bold bool) motor.Source {
	style, flags := "Regular", 0
	if bold {
		style, flags = "Bold", 1
	}
	t := motor.NewSource("text_gdiplus_v3", "text", motor.Settings{"text": s, "color": bgr, "font": map[string]any{"face": "Segoe UI", "style": style, "size": size, "flags": flags}})
	for range 50 { // the engine draws it with its next picture, and only then it has a size
		if w, _ := t.Size(); w > 0 || s == "" {
			break
		}
		time.Sleep(4 * time.Millisecond)
	}
	return t
}

const (
	ink   = 0xff0f0c0b // the dark of the brand
	white = 0xffffff
	grey  = 0xd6cec9
)

// drawOverlays leaves the caption and the clock as they should be. On the engine's thread.
func (s *Studio) drawOverlays() {
	t := s.set.take(s.set.Program)
	said := ""
	if s.set.Caption && t != nil && t.Title != "" {
		said = t.Title + "\n" + t.Subtitle
	}
	if said != s.caption.said {
		motor.SetChannel(chCaption, 0)
		s.caption.close()
		if said != "" {
			s.caption = s.newCaption(t.Title, t.Subtitle)
			s.caption.said = said
			motor.SetChannel(chCaption, s.caption.scene.Source())
		}
	}
	if s.set.Clock != (s.clock.scene != 0) {
		motor.SetChannel(chClock, 0)
		s.clock.close()
		if s.set.Clock {
			s.clock = s.newClock(time.Now())
			motor.SetChannel(chClock, s.clock.scene.Source())
		}
	}
}

// newCaption draws a dark box with a name and, under it, who it is.
func (s *Studio) newCaption(title, sub string) overlay {
	v := s.size()
	u := v.Height / 90 // 12 px in 1080
	o := overlay{scene: motor.NewScene("caption")}
	name := textSource(title, u*4, white, true)
	w, h := name.Size()
	o.srcs = append(o.srcs, name)
	var who motor.Source
	sw, sh := 0, 0
	if sub != "" {
		who = textSource(sub, u*3, grey, false)
		sw, sh = who.Size()
		o.srcs = append(o.srcs, who)
	}
	limit := v.Width * 7 / 10
	boxW, boxH := min(max(w, sw), limit)+u*4, h+sh+u*2
	x, y := v.Width/20, v.Height-v.Height/12-boxH
	box := motor.NewSource("color_source_v3", "box", motor.Settings{"color": ink, "width": boxW, "height": boxH})
	o.srcs = append(o.srcs, box)
	r := func(x, y, w, h int) motor.Rect {
		return motor.Rect{X: float32(x), Y: float32(y), W: float32(w), H: float32(h)}
	}
	o.scene.Add(box, r(x, y, boxW, boxH), false)
	o.scene.Add(name, r(x+u*2, y+u, min(w, limit), h), false)
	if who != 0 {
		o.scene.Add(who, r(x+u*2, y+u+h, min(sw, limit), sh), false)
	}
	return o
}

func hour(now time.Time) string { return now.Format("15:04") }

func (s *Studio) newClock(now time.Time) overlay {
	v := s.size()
	u := v.Height / 90
	o := overlay{scene: motor.NewScene("clock"), said: hour(now)}
	t := textSource(o.said, u*4, white, true)
	w, h := t.Size()
	boxW, boxH := w+u*3, h+u
	x, y := v.Width-v.Width/20-boxW, v.Height/15
	box := motor.NewSource("color_source_v3", "box", motor.Settings{"color": ink, "width": boxW, "height": boxH})
	o.srcs = append(o.srcs, t, box)
	o.scene.Add(box, motor.Rect{X: float32(x), Y: float32(y), W: float32(boxW), H: float32(boxH)}, false)
	o.scene.Add(t, motor.Rect{X: float32(x) + float32(u)*1.5, Y: float32(y) + float32(u)/2, W: float32(w), H: float32(h)}, false)
	return o
}

// tellTime moves the clock on. On the engine's thread.
func (s *Studio) tellTime(now time.Time) {
	if s.clock.scene != 0 && s.clock.said != hour(now) {
		s.clock.said = hour(now)
		s.clock.srcs[0].Update(motor.Settings{"text": s.clock.said})
	}
}
