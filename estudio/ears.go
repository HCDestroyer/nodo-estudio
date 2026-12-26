package estudio

import "strings"

// Ears is what the person who makes the program hears in the headphones. Nothing of it changes the program.
type Ears struct {
	Device  string `json:"device"` // of Windows; empty while none is chosen
	Name    string `json:"name"`
	Program bool   `json:"program"` // all that goes out, without choosing one by one
}

// doubled says whether the headphones are also being taken as «what this computer plays»: all that is listened to would go
// out again, late. def is where Windows plays now.
func (s *Settings) doubled(def func() string) bool {
	if s.Ears.Device == "" {
		return false
	}
	for _, m := range s.Mics {
		if !m.System || m.Muted && !m.Listen {
			continue
		}
		d := m.Device
		if d == "default" {
			d = def()
		}
		if strings.EqualFold(d, s.Ears.Device) {
			return true
		}
	}
	return false
}
