package estudio

import "testing"

func TestDoubled(t *testing.T) {
	def := func() string { return "{Phones}" }
	for _, c := range []struct {
		name string
		ears string
		mic  Mic
		want bool
	}{
		{"a microphone", "{phones}", Mic{Device: "{phones}"}, false},
		{"no headphones", "", Mic{Device: "default", System: true}, false},
		{"the same", "{phones}", Mic{Device: "{phones}", System: true}, true},
		{"the one of Windows", "{phones}", Mic{Device: "default", System: true}, true},
		{"another", "{other}", Mic{Device: "default", System: true}, false},
		{"muted", "{phones}", Mic{Device: "{phones}", System: true, Muted: true}, false},
		{"muted but listened to", "{phones}", Mic{Device: "{phones}", System: true, Muted: true, Listen: true}, true},
	} {
		s := Settings{Ears: Ears{Device: c.ears}, Mics: []Mic{c.mic}}
		if got := s.doubled(def); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
