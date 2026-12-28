// Package sim is a mixer that is not there: it answers as a small ATEM by the network, to try the control without one.
package sim

import (
	"encoding/binary"
	"errors"
	"math/rand/v2"
	"net"
	"sync"
	"time"

	"nodo/estudio/mixer"
)

// Mixer is the pretended mixer. Lose makes it miss one of every so many packets, by chance and in both ways.
type Mixer struct {
	Lose int

	c       *net.UDPConn
	mu      sync.Mutex
	who     *net.UDPAddr
	next    uint16
	out     uint16 // the last one written at least once
	got     uint16
	flying  map[uint16][]byte
	program uint16
	preview uint16
	moving  time.Time
	mute    bool
	end     chan struct{}
	sounds  []sound
	st      stills
}

type sound struct {
	input    uint16
	mic      bool
	how, can byte
	db       int32 // hundredths
}

// Start opens one at an address.
func Start(address string) (*Mixer, error) {
	a, err := net.ResolveUDPAddr("udp4", address)
	if err != nil {
		return nil, err
	}
	c, err := net.ListenUDP("udp4", a)
	if err != nil {
		return nil, err
	}
	m := &Mixer{c: c, program: 1, preview: 2, end: make(chan struct{})}
	for _, i := range []uint16{1, 2, 3, 4, 1301, 1302} { // all closed, as one just out of its box may be
		x := sound{input: i, how: 1, can: 7}
		if i > 1000 {
			x.mic, x.can = true, 3
		}
		m.sounds = append(m.sounds, x)
	}
	go m.listen()
	go m.beat()
	return m, nil
}

func (m *Mixer) Addr() string { return m.c.LocalAddr().String() }
func (m *Mixer) Close()       { close(m.end); m.c.Close() }

// Mute makes it stop answering, as when it is unplugged.
func (m *Mixer) Mute(on bool) { m.mu.Lock(); m.mute = on; m.mu.Unlock() }

// Press is somebody pressing a camera on the mixer itself.
func (m *Mixer) Press(input int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.program = uint16(input)
	m.tell()
}

func (m *Mixer) Now() (program, preview int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return int(m.program), int(m.preview)
}

func (m *Mixer) lost() bool {
	return m.mute || m.Lose > 0 && rand.IntN(m.Lose) == 0
}

func (m *Mixer) write(b []byte) {
	if m.who != nil && !m.lost() {
		_, _ = m.c.WriteToUDP(b, m.who)
	}
}

const session = 0x8001

func (m *Mixer) send(body []byte) {
	m.next = (m.next + 1) % (1 << 15)
	m.flying[m.next] = body
	m.flow()
}

// flow writes what waits, with no more than some without an answer.
func (m *Mixer) flow() {
	for m.out != m.next && int(m.next-m.out) > len(m.flying)-64 {
		m.out++
		m.write(mixer.Packet(mixer.FlagAck, session, 0, m.out, m.flying[m.out]))
	}
}

func two(v uint16) []byte { return binary.BigEndian.AppendUint16([]byte{0, 0}, v) }

func (m *Mixer) tell() {
	if m.flying == nil {
		return
	}
	moving := byte(0)
	if time.Now().Before(m.moving) {
		moving = 1
	}
	b := mixer.Command("PrgI", two(m.program))
	b = append(b, mixer.Command("PrvI", append(two(m.preview), 0, 0, 0, 0))...)
	m.send(append(b, mixer.Command("TrPs", []byte{0, moving, 0, 0, 0, 0, 0, 0})...))
}

var stereo = []byte{255, 255, 255, 255, 255, 255, 1, 0}

func (x sound) told() []byte {
	in, src := make([]byte, 16), make([]byte, 52)
	binary.BigEndian.PutUint16(in, x.input)
	binary.BigEndian.PutUint16(src, x.input)
	if x.mic {
		in[2] = 2
	}
	copy(src[8:], stereo)
	binary.BigEndian.PutUint32(src[44:], uint32(x.db))
	src[48], src[49] = x.can, x.how
	return append(mixer.Command("FAIP", in), mixer.Command("FASP", src)...)
}

func (m *Mixer) everything() {
	name := make([]byte, 44)
	copy(name, "ATEM Mini Pro")
	name[40] = 14
	m.send(append(mixer.Command("_ver", []byte{0, 2, 0, 30}), mixer.Command("_pin", name)...))
	inputs := []struct {
		id          uint16
		long, short string
		kind        byte
	}{{0, "Black", "BLK", 1}, {1, "Camera 1", "CAM1", 0}, {2, "Camera 2", "CAM2", 0}, {3, "Camera 3", "CAM3", 0}, {4, "Camera 4", "CAM4", 0}, {1000, "Color Bars", "BARS", 2}, {3010, "Media Player 1", "MP1", 4}}
	var b []byte
	for _, x := range inputs {
		d := make([]byte, 36)
		binary.BigEndian.PutUint16(d, x.id)
		copy(d[2:22], x.long)
		copy(d[22:26], x.short)
		d[26], d[32], d[34], d[35] = 1, x.kind, 0x1f, 1
		b = append(b, mixer.Command("InPr", d)...)
	}
	m.send(b)
	b = nil
	for _, x := range m.sounds {
		b = append(b, x.told()...)
	}
	m.send(b)
	m.send(m.allStills())
	m.tell()
	m.send(mixer.Command("InCm", []byte{1, 0, 0, 0}))
}

func (m *Mixer) listen() {
	b := make([]byte, 2048)
	for {
		n, from, err := m.c.ReadFromUDP(b)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}
		m.mu.Lock()
		if n >= mixer.Head && !m.lost() {
			m.take(b[:n], from)
		}
		m.mu.Unlock()
	}
}

func (m *Mixer) take(p []byte, from *net.UDPAddr) {
	flags, id := p[0]>>3, binary.BigEndian.Uint16(p[10:])
	if flags&mixer.FlagNew != 0 {
		m.who, m.next, m.out, m.got, m.flying = from, 0, 0, 0, nil
		m.write(mixer.Packet(mixer.FlagNew, binary.BigEndian.Uint16(p[2:]), 0, 0, []byte{2, 0, 0, 1, 0, 0, 0, 0}))
		return
	}
	if m.who == nil || from.String() != m.who.String() {
		return
	}
	if flags&mixer.FlagSeen != 0 {
		if m.flying == nil { // the greeting is over
			m.flying = map[uint16][]byte{}
			m.everything()
			return
		}
		upTo := binary.BigEndian.Uint16(p[4:])
		for k := range m.flying {
			if k <= upTo {
				delete(m.flying, k)
			}
		}
		m.flow()
	}
	if flags&mixer.FlagAck == 0 {
		return
	}
	fresh := id == m.got+1
	if fresh {
		m.got = id
	}
	m.write(mixer.Packet(mixer.FlagSeen, session, m.got, 0, nil))
	if !fresh {
		return
	}
	mixer.Commands(p[mixer.Head:], func(name string, d []byte) {
		switch name {
		case "CPgI":
			m.program = binary.BigEndian.Uint16(d[2:])
		case "CPvI":
			m.preview = binary.BigEndian.Uint16(d[2:])
		case "DCut":
			m.program, m.preview = m.preview, m.program
		case "DAut":
			m.moving = time.Now().Add(500 * time.Millisecond)
		case "CFSP":
			for i := range m.sounds {
				x := &m.sounds[i]
				if x.input != binary.BigEndian.Uint16(d[2:]) || string(d[8:16]) != string(stereo) {
					continue
				}
				mask := binary.BigEndian.Uint16(d)
				if mask&(1<<7) != 0 {
					x.db = int32(binary.BigEndian.Uint32(d[40:]))
				}
				if mask&(1<<8) != 0 && d[44]&x.can != 0 {
					x.how = d[44]
				}
				m.send(x.told())
			}
			return
		default:
			m.takeStill(name, d)
			return
		}
		m.tell()
	})
}

// beat sends again what was not answered, says something twice a second and ends the transitions.
func (m *Mixer) beat() {
	for i := 0; ; i++ {
		time.Sleep(50 * time.Millisecond)
		m.mu.Lock()
		if m.flying != nil {
			for k := m.next - uint16(len(m.flying)) - 8; k != m.out+1; k++ {
				if b, ok := m.flying[k]; ok && i%3 == 0 {
					m.write(mixer.Packet(mixer.FlagAck|mixer.FlagOld, session, 0, k, b))
				}
			}
			if !m.moving.IsZero() && time.Now().After(m.moving) {
				m.moving = time.Time{}
				m.program, m.preview = m.preview, m.program
				m.tell()
			}
			if f := m.st.fading; !f.IsZero() && time.Now().After(f) {
				m.st.fading = time.Time{}
				m.send(m.key())
			}
			if i%10 == 0 {
				m.send(nil)
			}
		}
		m.mu.Unlock()
		select {
		case <-m.end:
			return
		default:
		}
	}
}
