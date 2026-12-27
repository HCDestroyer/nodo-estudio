package mixer

import (
	"encoding/binary"
	"math"
	"slices"
	"strconv"
)

// Sound is what one of the inputs of the mixer adds to the sound that it sends.
type Sound struct {
	Input int `json:"input"`
	// Name is that of the camera, or the number of the microphone.
	Name string `json:"name"`
	Mic  bool   `json:"mic"`
	How  string `json:"how"`
	// Follows is whether it can be heard only while its camera is on air: the microphones have none.
	Follows bool    `json:"follows"`
	Volume  float64 `json:"volume"` // of its fader, in dB: 0 is as it comes
}

// How an input is heard.
const (
	SoundOff    = "off"
	SoundOn     = "on"
	SoundFollow = "follow"
)

// Limits of a fader. Under the lowest it is closed.
const (
	Quietest = -60
	Loudest  = 10
	closed   = -100
)

// As the mixer and its component write it.
var hows = map[byte]string{1: SoundOff, 2: SoundOn, 4: SoundFollow}

func howOf(s string) (byte, bool) {
	for k, v := range hows {
		if v == s {
			return k, true
		}
	}
	return 0, false
}

// fader is a volume that a mixer takes.
func fader(db float64) float64 {
	if math.IsNaN(db) || db <= Quietest {
		return closed
	}
	return min(db, Loudest)
}

func tenth(db float64) float64 { return math.Round(max(db, closed)*10) / 10 }

// source is a sound of an input: it has two when its sides go apart, and here they go together.
type source struct {
	input int
	id    [8]byte
	mic   bool
	how   byte
	can   byte
	db    float64
}

// sounds gives a line for each input, with the names of the cameras.
func sounds(all []source, inputs []Input) []Sound {
	var out []Sound
	all = slices.Clone(all)
	slices.SortStableFunc(all, func(a, b source) int { return a.input - b.input })
	mics := 0
	for i, s := range all {
		if i > 0 && all[i-1].input == s.input {
			continue
		}
		x := Sound{Input: s.input, Mic: s.mic, How: hows[s.how], Follows: s.can&4 != 0, Volume: tenth(s.db)}
		if s.mic {
			mics++
			x.Name = strconv.Itoa(mics)
		} else if at := slices.IndexFunc(inputs, func(i Input) bool { return i.ID == s.input && i.Camera }); at >= 0 {
			x.Name = inputs[at].Name
		} else {
			continue // what its media players sound like
		}
		out = append(out, x)
	}
	return out
}

// learnSound takes what the mixer tells of its sound: which inputs there are, and how each one is.
func (m *netMixer) learnSound(name string, d []byte) {
	at := func(input int, id []byte) int {
		return slices.IndexFunc(m.sources, func(s source) bool { return s.input == input && s.id == [8]byte(id) })
	}
	switch {
	case name == "FAIP" && len(d) >= 3:
		if m.mics == nil {
			m.mics = map[int]bool{}
		}
		m.mics[int(binary.BigEndian.Uint16(d))] = d[2] == 2
	case name == "FASP" && len(d) >= 50:
		s := source{input: int(binary.BigEndian.Uint16(d)), id: [8]byte(d[8:16]), can: d[48], how: d[49], db: float64(int32(binary.BigEndian.Uint32(d[44:]))) / 100}
		s.mic = m.mics[s.input]
		if i := at(s.input, d[8:16]); i >= 0 {
			m.sources[i] = s
		} else {
			m.sources = append(m.sources, s)
		}
	case name == "FASD" && len(d) >= 16: // it joined or parted its sides
		if i := at(int(binary.BigEndian.Uint16(d)), d[8:16]); i >= 0 {
			m.sources = slices.Delete(m.sources, i, i+1)
		}
	default:
		return
	}
	m.st.Sounds = sounds(m.sources, m.st.Inputs)
}

// orderSound writes the commands for the sound of an input.
func (m *netMixer) orderSound(o Order) (b []byte) {
	for _, s := range m.sources {
		if s.input != o.Input {
			continue
		}
		d := make([]byte, 48)
		binary.BigEndian.PutUint16(d[2:], uint16(s.input))
		copy(d[8:], s.id[:])
		if o.Do == Volume {
			binary.BigEndian.PutUint16(d, 1<<7)
			binary.BigEndian.PutUint32(d[40:], uint32(int32(math.Round(fader(o.DB)*100))))
		} else if how, ok := howOf(o.How); ok {
			binary.BigEndian.PutUint16(d, 1<<8)
			d[44] = how
		}
		b = append(b, Command("CFSP", d)...)
	}
	return b
}
