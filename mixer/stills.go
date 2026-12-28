package mixer

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"image"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Kept is a picture in the store of the mixer. N is its place, from zero.
type Kept struct {
	N    int    `json:"n"`
	Name string `json:"name"`
}

// Stills is all that the mixer does with its pictures: they are a camera more, or go over the others by its downstream key.
type Stills struct {
	Room   int    `json:"room"` // how many fit; none when it has no store
	Kept   []Kept `json:"kept"`
	Chosen int    `json:"chosen"` // that of its media player; -1 is none
	Over   bool   `json:"over"`   // it is over the cameras
	// Sending is how much of a picture has gone, in hundredths; -1 when none is going.
	Sending int  `json:"sending"`
	Failed  bool `json:"failed"` // the last one did not arrive
}

func noStills() Stills { return Stills{Chosen: -1, Sending: -1} }

func (s *Stills) set(n int, used bool, name string) {
	i := slices.IndexFunc(s.Kept, func(k Kept) bool { return k.N >= n })
	there := i >= 0 && s.Kept[i].N == n
	switch {
	case there && used:
		s.Kept[i].Name = name
	case there:
		s.Kept = slices.Delete(s.Kept, i, i+1)
	case used && i >= 0:
		s.Kept = slices.Insert(s.Kept, i, Kept{n, name})
	case used:
		s.Kept = append(s.Kept, Kept{n, name})
	}
}

// Free is the first place without a picture; -1 when it is full.
func (s *Stills) Free() int {
	for n := range s.Room {
		if !slices.ContainsFunc(s.Kept, func(k Kept) bool { return k.N == n }) {
			return n
		}
	}
	return -1
}

// StillSeen is whether changing the picture chosen would be seen on air.
func (s *State) StillSeen() bool {
	return s.Stills.Over || s.Program == firstPlayer
}

// fits is whether an order is about something that exists: the mixer would take a number too large for a small one, and do it
// to another picture or camera.
func (o Order) fits(s *State) bool {
	switch o.Do {
	case Choose, Drop:
		return o.Input >= 0 && o.Input < s.Stills.Room
	case Program, Preview, Hear, Volume:
		return o.Input >= 0 && o.Input <= math.MaxUint16
	}
	return true
}

const (
	firstPlayer = 3010
	firstKey    = 3011 // how much its picture covers
	giveUp      = 10 * time.Second
)

// shortName is a name that fits in the mixer.
func shortName(s string) string {
	s = strings.TrimSpace(s)
	for len(s) > 60 {
		_, n := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-n]
	}
	return s
}

// yuva gives a picture as the network protocol wants it: for each two points, two words with what they cover and, by turns,
// one of the two colours and their light, in ten bits.
func yuva(p *image.RGBA) []byte {
	out := make([]byte, 0, wide*tall*4)
	ten := func(v float64) uint32 { return uint32(math.Round(v)) }
	for y := range tall {
		row := p.Pix[y*p.Stride:]
		for x := 0; x < wide; x += 2 {
			var light [2]uint32
			var cover [2]uint32
			var cb, cr float64
			for i := range 2 {
				c := row[(x+i)*4:]
				r, g, b := float64(c[0])/255, float64(c[1])/255, float64(c[2])/255
				l := 0.2126*r + 0.7152*g + 0.0722*b
				light[i], cover[i] = ten(64+876*l), ten(64+876*float64(c[3])/255)
				cb += (b - l) / 1.8556 / 2
				cr += (r - l) / 1.5748 / 2
			}
			out = binary.BigEndian.AppendUint32(out, cover[0]<<20|ten(512+896*cb)<<10|light[0])
			out = binary.BigEndian.AppendUint32(out, cover[1]<<20|ten(512+896*cr)<<10|light[1])
		}
	}
	return out
}

var many = []byte{0xfe, 0xfe, 0xfe, 0xfe, 0xfe, 0xfe, 0xfe, 0xfe}

// shorten writes once what comes repeated: a mark, how many times, and the eight bytes.
func shorten(b []byte) []byte {
	out := make([]byte, 0, len(b)/4)
	for i := 0; i < len(b); {
		n := 1
		for i+(n+1)*8 <= len(b) && bytes.Equal(b[i:i+8], b[i+n*8:i+(n+1)*8]) {
			n++
		}
		if n > 3 {
			out = append(out, many...)
			out = binary.BigEndian.AppendUint64(out, uint64(n))
			out = append(out, b[i:i+8]...)
		} else {
			out = append(out, b[i:i+n*8]...)
		}
		i += n * 8
	}
	return out
}

// piece cuts what fits in a packet, without parting what was shortened.
func piece(b []byte, most int) int {
	most = most / 8 * 8
	n := 0
	for n < len(b) {
		k := 8
		if bytes.Equal(b[n:n+8], many) {
			k = 24
		}
		if n+k > most {
			break
		}
		n += k
	}
	return n
}

// upload is a picture on its way by the network.
type upload struct {
	id    uint16
	n     int
	name  string
	raw   int
	hash  [16]byte
	left  []byte
	all   int
	asked bool // the store is ours
	named bool
	at    time.Time // of the last answer
	start time.Time
}

// readyPicture is one as the network protocol takes it.
type readyPicture struct {
	name string
	raw  int
	hash [16]byte
	left []byte
	err  error
}

// prepare makes a picture ready on the side: a large one takes seconds, and the cameras cannot wait for it.
func (m *netMixer) prepare(o Order) {
	s := &m.st.Stills
	if m.up != nil || m.making || s.Room == 0 {
		return
	}
	if s.Free() < 0 {
		s.Failed = true
		return
	}
	m.making, s.Sending, s.Failed = true, 0, false
	made := m.made
	go func() {
		p, err := Picture(o.File, o.Where, o.Size)
		if err != nil {
			made <- readyPicture{err: err}
			return
		}
		b := yuva(p)
		made <- readyPicture{name: shortName(o.Name), raw: len(b), hash: md5.Sum(b), left: shorten(b)}
	}()
}

// load begins to send a picture. First it asks for the store: only one at a time may write in it.
func (m *netMixer) load(p readyPicture) {
	s := &m.st.Stills
	m.making = false
	n := s.Free()
	if n < 0 || p.err != nil {
		s.Sending, s.Failed = -1, true
		return
	}
	m.uploads++
	m.up = &upload{id: m.uploads, n: n, name: p.name, raw: p.raw, hash: p.hash, left: p.left, at: time.Now(), start: time.Now()}
	m.up.all = len(m.up.left)
	m.send(Command("LOCK", []byte{0, 0, 1, 0}))
}

func (m *netMixer) ask() {
	d := make([]byte, 16)
	binary.BigEndian.PutUint16(d, m.up.id)
	binary.BigEndian.PutUint16(d[6:], uint16(m.up.n))
	binary.BigEndian.PutUint32(d[8:], uint32(m.up.raw))
	binary.BigEndian.PutUint16(d[12:], 1)
	m.send(Command("FTSD", d))
}

func (m *netMixer) loaded(ok bool) {
	n := m.up.n
	m.up = nil
	m.send(Command("LOCK", []byte{0, 0, 0, 0}))
	m.st.Stills.Sending, m.st.Stills.Failed = -1, !ok
	if ok && !m.st.StillSeen() { // it is what comes next
		m.choose(n)
	}
}

func (m *netMixer) choose(n int) { m.send(Command("MPSS", []byte{3, 0, 1, byte(n), 0, 0, 0, 0})) }

// late gives up when the mixer does not answer.
func (m *netMixer) late(now time.Time) {
	if m.up != nil && now.Sub(m.up.at) > giveUp {
		m.loaded(false)
	}
}

// learnStills takes what the mixer tells of its pictures.
func (m *netMixer) learnStills(name string, d []byte) {
	s, u16 := &m.st.Stills, func(at int) int { return int(binary.BigEndian.Uint16(d[at:])) }
	ours := func() bool { return m.up != nil && len(d) >= 2 && u16(0) == int(m.up.id) }
	switch {
	case name == "_mpl" && len(d) >= 2:
		s.Room = int(d[0])
	case name == "MPfe" && len(d) >= 24 && d[0] == 0:
		long := min(u16(22), len(d)-24)
		s.set(u16(2), d[4] != 0, text(d[24:24+long]))
	case name == "MPCE" && len(d) >= 4 && d[0] == 0:
		s.Chosen = -1
		if d[1] == 1 {
			s.Chosen = int(d[2])
		}
	case name == "DskS" && len(d) >= 4 && d[0] == 0:
		s.Over, m.fading = d[1] != 0, d[2] != 0
	case name == "LKOB" && m.up != nil && !m.up.asked:
		m.up.asked, m.up.at = true, time.Now()
		m.ask()
	case name == "FTCD" && len(d) >= 10 && ours():
		m.up.at = time.Now()
		if !m.up.named {
			m.up.named = true
			f := make([]byte, 212)
			binary.BigEndian.PutUint16(f, m.up.id)
			copy(f[2:66], m.up.name)
			copy(f[194:], m.up.hash[:])
			m.send(Command("FTFD", f))
		}
		for range u16(8) {
			n := piece(m.up.left, min(u16(6), 1400))
			if n == 0 {
				break
			}
			f := make([]byte, 4, 4+n)
			binary.BigEndian.PutUint16(f, m.up.id)
			binary.BigEndian.PutUint16(f[2:], uint16(n))
			m.send(Command("FTDa", append(f, m.up.left[:n]...)))
			m.up.left = m.up.left[n:]
		}
		s.Sending = 100 - 100*len(m.up.left)/max(m.up.all, 1)
	case name == "FTDC" && ours():
		m.loaded(true)
	case name == "FTDE" && len(d) >= 3 && ours():
		if d[2] == 1 && time.Since(m.up.start) < giveUp { // it is busy: once more
			m.ask()
			return
		}
		m.loaded(false)
	}
}

// orderStills does what is asked with the pictures.
func (m *netMixer) orderStills(o Order) {
	s := &m.st.Stills
	switch o.Do {
	case Load:
		m.prepare(o)
	case Choose:
		m.choose(o.Input)
	case Drop:
		m.send(Command("CSTL", []byte{byte(o.Input), 0, 0, 0}))
	case Over:
		if o.On == s.Over || m.fading {
			return
		}
		if o.On { // it may be showing another thing
			m.send(Command("CDsF", binary.BigEndian.AppendUint16([]byte{0, 0}, firstPlayer)))
			m.send(Command("CDsC", binary.BigEndian.AppendUint16([]byte{0, 0}, firstKey)))
			m.send(Command("CDsG", []byte{1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0}))
		}
		m.fading = true // until it says so itself: asked twice, it would come and go
		m.send(Command("DDsA", []byte{0, 0, 0, 0}))
	}
}
