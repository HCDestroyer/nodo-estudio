package estudio

import (
	"fmt"
	"net"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"nodo/estudio/motor"
)

// openTake opens a take. On the engine's thread.
func (s *Studio) openTake(t Take) {
	o := &one{scene: motor.NewScene(t.ID)}
	s.open[t.ID] = o
	v := s.size()
	full := motor.Rect{W: float32(v.Width), H: float32(v.Height)}
	switch t.Kind {
	case KindMix:
		s.fillMix(o, t)
		return
	case KindWait:
		o.src = motor.NewSource("color_source_v3", t.ID, motor.Settings{"color": 0xff0f0c0b, "width": v.Width, "height": v.Height})
		o.scene.Add(o.src, full, false)
		words := textSource("Volvemos en un momento", v.Height/12, 0xf6f4f3, false)
		o.extra = append(o.extra, words)
		w, h := words.Size()
		o.scene.Add(words, motor.Rect{X: float32(v.Width-w) / 2, Y: float32(v.Height-h) / 2, W: float32(w), H: float32(h)}, false)
	default:
		kind, set := s.input(t)
		o.src = motor.NewSource(kind, t.ID, set)
		o.item = o.scene.Add(o.src, full, false)
	}
	o.src.Keep(true)
	s.soundOf(o, t)
	if t.Sound {
		o.meter = s.e.NewMeter(o.src)
	}
}

// input says which source of the engine a take needs.
func (s *Studio) input(t Take) (string, motor.Settings) {
	switch t.Kind {
	case KindCamera:
		return "dshow_input", motor.Settings{"video_device_id": t.Device, "hw_decode": true, "deactivate_when_not_showing": false}
	case KindScreen:
		return "monitor_capture", motor.Settings{"monitor_id": t.Device, "method": 0, "capture_cursor": true}
	case KindWindow:
		return "window_capture", motor.Settings{"window": t.Device, "method": 0, "cursor": true, "client_area": true, "capture_audio": t.Sound}
	case KindImage:
		return "image_source", motor.Settings{"file": filepath.ToSlash(t.File)}
	case KindWeb:
		return s.webTake(t)
	case KindSaver:
		if s.noWeb {
			return "color_source_v3", motor.Settings{"color": 0xff0f0c0b, "width": s.size().Width, "height": s.size().Height}
		}
		kind, set := webPage("http://"+s.layer.ln.Addr().String()+"/"+s.layer.key+"/salva.html?id="+t.ID, s.size(), "")
		set["fps"], set["reroute_audio"] = 30, false
		return kind, set
	case KindStream:
		return "ffmpeg_source", t.streamSettings()
	case KindPhone:
		host := s.opt.Phones
		if host == "" {
			host = "0.0.0.0"
		}
		in := fmt.Sprintf("srt://%s?mode=listener&passphrase=%s&latency=%d", net.JoinHostPort(host, strconv.Itoa(t.Port)), t.Key, phoneLatency*1000)
		return "ffmpeg_source", motor.Settings{"is_local_file": false, "input": in, "input_format": "mpegts", "hw_decode": true, "reconnect_delay_sec": 1, "restart_on_activate": false, "clear_on_media_end": true, "buffering_mb": 1}
	}
	speed := 100
	if t.slow > 0 {
		speed = t.slow
	}
	return "ffmpeg_source", motor.Settings{"is_local_file": true, "local_file": filepath.ToSlash(t.File), "looping": t.Loop, "hw_decode": true, "restart_on_activate": !t.Loop, "clear_on_media_end": false, "speed_percent": speed}
}

// webPage opens a page of the size of the picture. Its sound goes to the program, as that of any other take.
func webPage(url string, v motor.Video, css string) (string, motor.Settings) {
	return "browser_source", motor.Settings{"url": url, "width": v.Width, "height": v.Height, "fps_custom": true, "fps": v.FPS, "reroute_audio": true, "css": css,
		"shutdown": false, "restart_when_active": false, "webpage_control_level": 0}
}

const phoneLatency = 300 // ms

// places of each layout, over a picture of 16 by 9.
var places = map[string][]motor.Rect{
	"side":   {{X: 0, Y: 0, W: 8, H: 9}, {X: 8, Y: 0, W: 8, H: 9}},
	"corner": {{X: 0, Y: 0, W: 16, H: 9}, {X: 11.2, Y: 6.1, W: 4.32, H: 2.43}},
	"three":  {{X: 0, Y: 0, W: 10.5, H: 9}, {X: 10.5, Y: 0, W: 5.5, H: 4.5}, {X: 10.5, Y: 4.5, W: 5.5, H: 4.5}},
	"four":   {{X: 0, Y: 0, W: 8, H: 4.5}, {X: 8, Y: 0, W: 8, H: 4.5}, {X: 0, Y: 4.5, W: 8, H: 4.5}, {X: 8, Y: 4.5, W: 8, H: 4.5}},
}

func (s *Studio) fillMix(o *one, t Take) {
	k := float32(s.size().Height) / 9
	for i, r := range places[t.Layout] {
		if i >= len(t.Parts) {
			return
		}
		p := s.open[t.Parts[i]]
		if p == nil || p.src == 0 {
			continue
		}
		whole := t.Layout == "corner" && i == 0
		it := o.scene.Add(p.scene.Source(), motor.Rect{X: r.X * k, Y: r.Y * k, W: r.W * k, H: r.H * k}, !whole)
		if v := s.size(); !s.set.Output.Light {
			it.SetScale(wayTo(v.Width, v.Height, r.W*k, r.H*k))
		}
	}
}

// soundOf applies the volume of a take. Its sound only reaches the program while the take is on air.
func (s *Studio) soundOf(o *one, t Take) {
	if o.src != 0 {
		o.src.SetVolume(gain(t.Volume))
		o.quiet, o.listen, o.dumb = t.Muted || !t.Sound, t.Listen && t.Sound, !t.Sound
		o.once = t.Kind == KindVideo && !t.Loop
		s.route()
	}
}

// closeTake is run on the engine's thread, once nothing shows the take.
func (s *Studio) closeTake(id string) {
	o := s.open[id]
	if o == nil {
		return
	}
	delete(s.open, id)
	if o.src != 0 && s.using.src == o.src {
		s.endUse(true)
	}
	if s.draft.page == id {
		s.lookAt(0, false)
	}
	if o.meter != nil {
		o.meter.Close()
	}
	o.scene.Release()
	if o.src != 0 {
		o.way.wake(o.src, false)
		o.src.Keep(false)
		o.src.Release()
	}
	for _, x := range o.extra {
		x.Release()
	}
}

// useDesk talks with the mixer of the takes, if there is one.
func (s *Studio) useDesk() {
	if t := s.set.deskTake(); t != nil {
		s.desk.use(t.Mixer)
	} else {
		s.desk.use(nil)
	}
}

// AddTake opens a new take and leaves it in the preview.
func (s *Studio) AddTake(t Take) (Take, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.set.Takes) >= MaxTakes {
		return t, ErrFull
	}
	t.ID, t.Muted = random(8), false
	if t.Volume == 0 {
		t.Volume = 100
	}
	if t.Kind == KindWait {
		return t, ErrInvalid
	}
	if err := s.set.check(&t); err != nil {
		return t, err
	}
	if (t.Kind == KindWeb || t.Kind == KindSaver) && s.noWeb {
		return t, ErrOpen
	}
	if t.Kind == KindSaver {
		v := *t.Saver
		if err := v.check(s.graphicsDir()); err != nil {
			return t, err
		}
		t.Saver, t.Sound = &v, false
	} else {
		t.Saver = nil
	}
	if t.Kind == KindPhone {
		t.Port, t.Key, t.Sound = s.freePort(), random(16), true
	}
	// The waiting screen stays the last one.
	at := len(s.set.Takes)
	if s.set.Takes[at-1].ID == "wait" {
		at--
	}
	s.set.Takes = slices.Insert(s.set.Takes, at, t)
	s.set.Preview = t.ID
	s.useDesk()
	s.e.Do(func() { s.openTake(t); s.cells() })
	s.show()
	s.keep()
	return t, nil
}

const firstPort = 9710

func (s *Studio) freePort() int {
	for p := firstPort; ; p++ {
		if !slices.ContainsFunc(s.set.Takes, func(t Take) bool { return t.Port == p }) {
			return p
		}
	}
}

// ChangeTake changes the name, caption, sound or parts of a take, or the address of a signal. What else it opens does not
// change: that is a new take.
func (s *Studio) ChangeTake(n Take) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.set.take(n.ID)
	if t == nil {
		return ErrNotFound
	}
	next := *t
	next.Name, next.Title, next.Subtitle, next.Sound, next.Volume, next.Muted, next.Loop = n.Name, n.Title, n.Subtitle, n.Sound, n.Volume, n.Muted, n.Loop
	next.Mixer, next.Group, next.Listen = n.Mixer, n.Group, t.Listen && n.Sound
	moved := (t.Kind == KindStream || t.Kind == KindWeb) && n.URL != "" && n.URL != t.URL
	if moved {
		next.URL = n.URL
	}
	if t.Kind == KindWeb && n.Zoom != t.Zoom {
		next.Zoom, moved = n.Zoom, true
	}
	var old []Item
	if t.Kind == KindSaver && n.Saver != nil {
		v := *n.Saver
		if err := v.check(s.graphicsDir()); err != nil {
			return err
		}
		old, next.Saver = t.Saver.Items, &v
	}
	loops := t.Kind == KindVideo && n.Loop != t.Loop
	heard := t.Kind == KindWindow && n.Sound != t.Sound
	again := t.Kind == KindMix && n.Layout != "" && (n.Layout != t.Layout || !slices.Equal(n.Parts, t.Parts))
	if again {
		next.Layout, next.Parts = n.Layout, n.Parts
	}
	if again && n.ID == s.set.Program {
		return ErrOnAir
	}
	if t.Kind != KindImage && t.Kind != KindVideo { // a file that is gone can still be renamed
		if err := s.set.check(&next); err != nil {
			return err
		}
	}
	*t = next
	s.sweep(old)
	s.useDesk()
	s.e.Do(func() {
		if again {
			s.reopen(next)
			return
		}
		if o := s.open[n.ID]; o != nil {
			if moved {
				_, set := s.input(next)
				o.src.Update(set)
			}
			if loops || heard {
				_, set := s.input(next)
				o.src.Update(set)
			}
			s.soundOf(o, next)
			if next.Sound && o.meter == nil && o.src != 0 {
				o.meter = s.e.NewMeter(o.src)
			} else if !next.Sound && o.meter != nil {
				o.meter.Close()
				o.meter = nil
			}
		}
	})
	s.show()
	s.keep()
	return nil
}

// reopen closes a take and opens it with other settings. It is not on air. On the engine's thread.
func (s *Studio) reopen(t Take) {
	if m := s.monitors["preview"]; m != nil && s.set.Preview == t.ID {
		m.Show(s.open["wait"].scene.Source())
	}
	s.e.SetCells(nil)
	s.closeTake(t.ID)
	s.openTake(t)
	s.cells()
}

// RemoveTake closes a take, and the mixes that were made with it.
func (s *Studio) RemoveTake(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.set.take(id)
	if t == nil || t.Kind == KindWait {
		return ErrNotFound
	}
	if id == s.set.Program {
		return ErrOnAir
	}
	users := []Take{}
	for _, m := range s.set.Takes {
		if m.Kind == KindMix && slices.Contains(m.Parts, id) {
			if m.ID == s.set.Program {
				return ErrOnAir
			}
			users = append(users, m)
		}
	}
	saver := t.Saver
	s.set.Takes = slices.DeleteFunc(s.set.Takes, func(x Take) bool {
		return x.ID == id || slices.ContainsFunc(users, func(u Take) bool { return u.ID == x.ID })
	})
	if s.set.take(s.set.Preview) == nil {
		s.set.Preview = "wait"
	}
	_ = s.set.checkAuto()
	s.set.Replay.check(s.set.moves)
	s.tendRings(time.Now())
	if p := &s.pilot; p.next != nil && p.next.Take == id {
		p.next = nil
	}
	s.show()
	s.e.Do(func() {
		s.cells()
		for _, u := range users {
			s.closeTake(u.ID)
		}
		s.closeTake(id)
	})
	if saver != nil {
		s.sweep(saver.Items)
	}
	s.useDesk()
	s.keep()
	return nil
}
