package estudio

import (
	"slices"

	"nodo/estudio/motor"
)

// openMic opens a sound device. On the engine's thread.
func (s *Studio) openMic(m Mic) {
	used := map[int]bool{}
	for _, c := range s.mics {
		used[c.at] = true
	}
	at := chMics
	for used[at] {
		at++
	}
	kind := "wasapi_input_capture"
	if m.System {
		kind = "wasapi_output_capture"
	}
	c := &channel{src: motor.NewSource(kind, m.ID, motor.Settings{"device_id": m.Device}), at: at}
	s.mics[m.ID] = c
	c.apply(m)
	s.route() // before it reaches the program
	c.meter = s.e.NewMeter(c.src)
	motor.SetChannel(at, c.src)
}

func (c *channel) apply(m Mic) {
	c.src.SetVolume(gain(m.Volume))
	c.quiet, c.listen = m.Muted, m.Listen
	c.src.SetDelay(m.DelayMs)
}

func (s *Studio) closeMic(id string) {
	c := s.mics[id]
	if c == nil {
		return
	}
	delete(s.mics, id)
	motor.SetChannel(c.at, 0)
	c.meter.Close()
	c.src.Release()
}

// AddMic opens a microphone, a mixing desk or what this computer plays.
func (s *Studio) AddMic(m Mic) (Mic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m.Device == "" || m.Name == "" || len(m.Name) > 120 {
		return m, ErrInvalid
	}
	if len(s.set.Mics) >= maxMics {
		return m, ErrFull
	}
	if slices.ContainsFunc(s.set.Mics, func(x Mic) bool { return x.Device == m.Device && x.System == m.System }) {
		return m, ErrBusy
	}
	m.ID, m.Volume, m.Muted, m.DelayMs, m.Listen = random(8), 100, false, 0, false
	s.set.Mics = append(s.set.Mics, m)
	s.e.Do(func() { s.openMic(m) })
	s.tendEars()
	s.keep()
	return m, nil
}

// ChangeMic changes the name, volume, mute or delay.
func (s *Studio) ChangeMic(n Mic) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.set.Mics {
		m := &s.set.Mics[i]
		if m.ID != n.ID {
			continue
		}
		if n.Name == "" || len(n.Name) > 120 {
			return ErrInvalid
		}
		m.Name, m.Muted = n.Name, n.Muted
		m.Volume, m.DelayMs = min(max(n.Volume, 0), 100), min(max(n.DelayMs, 0), 2000)
		s.e.Do(func() { s.mics[m.ID].apply(*m) })
		s.tendEars()
		s.keep()
		return nil
	}
	return ErrNotFound
}

func (s *Studio) RemoveMic(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mics[id] == nil {
		return ErrNotFound
	}
	s.set.Mics = slices.DeleteFunc(s.set.Mics, func(m Mic) bool { return m.ID == id })
	_ = s.set.checkAuto()
	s.e.Do(func() { s.closeMic(id) })
	s.tendEars()
	s.keep()
	return nil
}

// Devices is what can be opened on this computer.
type Devices struct {
	Cameras  []Camera       `json:"cameras"`
	Sounds   []motor.Device `json:"sounds"` // that a camera can bring
	Screens  []motor.Device `json:"screens"`
	Windows  []motor.Device `json:"windows"`
	Mics     []motor.Device `json:"mics"`
	Speakers []motor.Device `json:"speakers"`
	Playing  string         `json:"playing"` // the speaker Windows uses now
}

func (s *Studio) Devices() Devices {
	var d Devices
	s.e.Do(func() {
		d = Devices{Sounds: cameraSounds(), Screens: motor.Devices("monitor_capture", "monitor_id"),
			Windows: motor.Devices("window_capture", "window"), Mics: motor.Devices("wasapi_input_capture", "device_id"),
			Speakers: motor.Devices("wasapi_output_capture", "device_id")}
		d.Cameras = cameras(d.Sounds, d.Mics)
	})
	for _, l := range []*[]motor.Device{&d.Sounds, &d.Screens, &d.Windows, &d.Mics, &d.Speakers} {
		if *l == nil {
			*l = []motor.Device{}
		}
		*l = slices.DeleteFunc(*l, func(x motor.Device) bool { return x.ID == "DUMMY" })
	}
	d.Cameras = slices.DeleteFunc(d.Cameras, func(x Camera) bool { return x.ID == "DUMMY" })
	d.Playing = motor.DefaultSpeaker()
	return d
}
