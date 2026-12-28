package estudio

import (
	"slices"
	"strings"
	"time"

	"nodo/estudio/motor"
)

// Camera is a camera, a capture card or a mixer, with the sound that comes by the same cable. Windows shows them as two
// things that have nothing to do with each other.
type Camera struct {
	motor.Device
	Sound string `json:"sound,omitempty"` // to open it with the picture
	Mic   string `json:"mic,omitempty"`   // to open it alone, as a microphone
}

// soundOfCamera looks for the sound of a camera by its name: "Micrófono (Blackmagic Design)" is of "Blackmagic Design". With
// none, or several, it is for the person to say.
func soundOfCamera(name string, all []motor.Device) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return ""
	}
	found := ""
	for _, d := range all {
		n := strings.ToLower(d.Name)
		inside := n
		if i := strings.LastIndex(n, "("); i >= 0 && strings.HasSuffix(n, ")") {
			inside = n[i+1 : len(n)-1]
			if number, rest, ok := strings.Cut(inside, "- "); ok && strings.Trim(number, "0123456789") == "" {
				inside = rest // Windows counts those that are the same
			}
		}
		if inside != name {
			continue
		}
		if found != "" {
			return ""
		}
		found = d.ID
	}
	return found
}

// cameras are those that there are, each with its sound.
func cameras(sounds, mics []motor.Device) []Camera {
	out := []Camera{}
	all := motor.Devices("dshow_input", "video_device_id")
	for _, d := range all {
		c := Camera{Device: d}
		if n := slices.IndexFunc(all, func(x motor.Device) bool { return x.ID != d.ID && x.Name == d.Name }); n < 0 { // of two that are the same nobody knows
			c.Sound, c.Mic = soundOfCamera(d.Name, sounds), soundOfCamera(d.Name, mics)
		}
		out = append(out, c)
	}
	return out
}

func cameraSounds() []motor.Device {
	return slices.DeleteFunc(motor.Devices("dshow_input", "audio_device_id"), func(d motor.Device) bool { return d.ID == "DUMMY" })
}

// pair finds the sound of a camera that is asked to be heard and does not say which one it is. s.mu is held.
func (s *Studio) pair(t *Take) {
	if t.Kind != KindCamera || !t.Sound || t.Audio != "" {
		return
	}
	s.e.Do(func() {
		for _, c := range cameras(cameraSounds(), nil) {
			if c.ID == t.Device {
				t.Audio = c.Sound
			}
		}
	})
}

// checkMixerSound says whether the sound of the ATEM is used and all of its inputs are closed. s.mu is held.
func (s *Studio) checkMixerSound() (c Check, ok bool) {
	t := s.set.deskTake()
	if t == nil || !s.desk.mute() {
		return c, false
	}
	used := t.Sound && !t.Muted
	if !used && len(s.set.Mics) > 0 {
		s.e.Do(func() {
			for _, x := range cameras(nil, motor.Devices("wasapi_input_capture", "device_id")) {
				used = used || x.ID == t.Device && x.Mic != "" && slices.ContainsFunc(s.set.Mics, func(m Mic) bool { return m.Device == x.Mic && !m.Muted })
			}
		})
	}
	return Check{ID: "mixer", State: CheckWarn, Why: "closed", About: []string{t.ID}}, used
}

const (
	soundLate  = 2500 * time.Millisecond
	soundTries = 4
	soundFirm  = 30 * time.Second
)

// flow follows the sound of a camera. Windows opens it now and then and gives nothing, not even silence, until it is opened
// again.
type flow struct {
	came  int       // the measures the meter had
	at    time.Time // when the last one came, or since when it is waited for
	tried time.Time
	tries int
	began bool // it has come since it was asked for
}

// look says whether to open the camera again. That takes its picture away for a moment: with a sound that did come, it is
// not done while it is seen.
func (f *flow) look(came int, seen bool, now time.Time) (again bool) {
	switch {
	case came > f.came:
		f.came, f.at, f.began = came, now, true
		if now.Sub(f.tried) > soundFirm {
			f.tries = 0
		}
	case came < f.came || f.at.IsZero(): // another meter
		f.came, f.at = came, now
	case now.Sub(f.at) > soundLate && f.tries < soundTries && !(seen && f.began):
		f.tries++
		f.at, f.tried = now, now
		return true
	}
	return false
}

// lost says whether the sound does not come, and opening again is not the way or did not do.
func (f *flow) lost(now time.Time) bool {
	return !f.at.IsZero() && now.Sub(f.at) > 2*soundLate
}

// tendSound opens a camera again when its sound does not come. On the engine's thread, with a picture in the camera.
func (s *Studio) tendSound(o *one, t *Take, now time.Time) {
	if t == nil || t.Kind != KindCamera || !t.Sound || t.Audio == "" || o.meter == nil {
		o.flow = flow{}
		return
	}
	p := s.set.take(s.set.Program)
	seen := t.ID == s.set.Program || p != nil && p.Kind == KindMix && slices.Contains(p.Parts, t.ID)
	if o.flow.look(o.meter.Came(), seen, now) {
		_, set := s.input(*t)
		o.src.Update(set)
	}
}
