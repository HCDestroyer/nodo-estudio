package sim

import (
	"bytes"
	"encoding/binary"
	"time"

	"nodo/estudio/mixer"
)

// Room is how many pictures it keeps.
const Room = 20

// stills are the pictures of the pretended mixer: it keeps their points as they came, to look at them.
type stills struct {
	names  [Room]string
	points [Room][]byte
	chosen byte
	over   bool
	fading time.Time

	id    uint16
	at    int
	raw   int
	came  []byte
	name  string
	asked int
}

// Points are those of a picture that arrived.
func (m *Mixer) Points(n int) []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.st.points[n]
}

func (m *Mixer) still(n int) []byte {
	name := m.st.names[n]
	d := make([]byte, 24, 24+len(name))
	d[3], d[23] = byte(n), byte(len(name))
	if name != "" {
		d[4] = 1
	}
	return mixer.Command("MPfe", append(d, name...))
}

func (m *Mixer) player() []byte { return mixer.Command("MPCE", []byte{0, 1, m.st.chosen, 0}) }

func (m *Mixer) key() []byte {
	d := make([]byte, 8)
	if m.st.over {
		d[1] = 1
	}
	if time.Now().Before(m.st.fading) {
		d[2] = 1
	}
	return mixer.Command("DskS", d)
}

func (m *Mixer) allStills() []byte {
	b := mixer.Command("_mpl", []byte{Room, 0, 0, 0})
	for n := range Room {
		b = append(b, m.still(n)...)
	}
	return append(append(b, m.player()...), m.key()...)
}

// more asks for some more pieces of the picture that is coming.
func (m *Mixer) more() {
	m.st.asked = 8
	d := make([]byte, 12)
	binary.BigEndian.PutUint16(d, m.st.id)
	binary.BigEndian.PutUint16(d[6:], 1396)
	binary.BigEndian.PutUint16(d[8:], 8)
	m.send(mixer.Command("FTCD", d))
}

func (m *Mixer) takeStill(name string, d []byte) {
	s := &m.st
	id := binary.BigEndian.AppendUint16(nil, s.id)
	switch name {
	case "LOCK":
		if d[2] != 0 {
			m.send(mixer.Command("LKOB", []byte{0, 0, 0, 0}))
		}
	case "FTSD":
		s.id, s.at, s.raw, s.came = binary.BigEndian.Uint16(d), int(binary.BigEndian.Uint16(d[6:])), int(binary.BigEndian.Uint32(d[8:])), nil
		m.more()
	case "FTFD":
		n, _, _ := bytes.Cut(d[2:66], []byte{0})
		s.name = string(n)
	case "FTDa":
		mark := bytes.Repeat([]byte{0xfe}, 8)
		for b := d[4 : 4+binary.BigEndian.Uint16(d[2:])]; len(b) >= 8; {
			if bytes.Equal(b[:8], mark) {
				s.came = append(s.came, bytes.Repeat(b[16:24], int(binary.BigEndian.Uint64(b[8:])))...)
				b = b[24:]
				continue
			}
			s.came = append(s.came, b[:8]...)
			b = b[8:]
		}
		if s.asked--; len(s.came) >= s.raw {
			s.names[s.at], s.points[s.at] = s.name, s.came
			m.send(append(m.still(s.at), mixer.Command("FTDC", append(id, 0, 0))...))
		} else if s.asked == 0 {
			m.more()
		}
	case "CSTL":
		s.names[d[0]] = ""
		m.send(m.still(int(d[0])))
	case "MPSS":
		if d[0]&2 != 0 {
			s.chosen = d[3]
		}
		m.send(m.player())
	case "DDsA":
		s.over, s.fading = !s.over, time.Now().Add(200*time.Millisecond)
		m.send(m.key())
	}
}

// Keep puts a picture in a place, as if somebody else had.
func (m *Mixer) Keep(n int, name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.st.names[n] = name
}
