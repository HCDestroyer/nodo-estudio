package mixer

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"slices"
	"strings"
	"time"
)

// The mixer's protocol: UDP packets with a header of 12 bytes and then commands, each with its length, four letters and its
// data. Both sides number the packets that need an answer and send them again when it does not come. Its layout is known
// from public descriptions; sofie-atem-connection (MIT) is the usual reference.
const (
	Port = "9910"

	Head     = 12
	FlagAck  = 0x01 // it wants an answer
	FlagNew  = 0x02 // the greeting
	FlagOld  = 0x04 // sent again
	FlagAsk  = 0x08 // send again from the number at byte 6
	FlagSeen = 0x10 // up to the number at byte 4
	most     = 1 << 15
)

const (
	window = 64              // packets without an answer: with more, sending them all again is what fills the network
	quiet  = 3 * time.Second // without a word it is lost
	repeat = 100 * time.Millisecond
)

// Packet puts a header before some commands.
func Packet(flags byte, session, seen, id uint16, body []byte) []byte {
	b := make([]byte, Head, Head+len(body))
	binary.BigEndian.PutUint16(b, uint16(flags)<<11|uint16(Head+len(body)))
	binary.BigEndian.PutUint16(b[2:], session)
	binary.BigEndian.PutUint16(b[4:], seen)
	binary.BigEndian.PutUint16(b[10:], id)
	return append(b, body...)
}

// Command is one of the commands of a packet.
func Command(name string, data []byte) []byte {
	b := make([]byte, 8, 8+len(data))
	binary.BigEndian.PutUint16(b, uint16(8+len(data)))
	copy(b[4:], name)
	return append(b, data...)
}

// Commands goes through those of a packet.
func Commands(b []byte, f func(name string, data []byte)) {
	for len(b) >= 8 {
		n := int(binary.BigEndian.Uint16(b))
		if n < 8 || n > len(b) {
			return
		}
		f(string(b[4:8]), b[8:n])
		b = b[n:]
	}
}

type sent struct {
	id   uint16
	body []byte
	at   time.Time
}

type netMixer struct {
	c       net.Conn
	session uint16
	last    uint16 // of the mixer's packets, in order
	next    uint16
	flying  []sent
	waiting [][]byte // orders with too many before them still without an answer
	st      State
	whole   bool // it has told everything of itself
	heard   time.Time
	sources []source
	mics    map[int]bool
	up      *upload
	uploads uint16
	fading  bool // what goes over the cameras comes or goes
	making  bool // a picture is being made ready
	made    chan readyPicture
}

// Net talks with the mixer at an address until ctx ends or it stops answering. Each time something changes, tell is called.
func Net(ctx context.Context, address string, orders <-chan Order, tell func(State)) error {
	if _, _, err := net.SplitHostPort(address); err != nil {
		address = net.JoinHostPort(strings.Trim(address, "[]"), Port)
	}
	c, err := (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "udp", address)
	if err != nil {
		return ErrNone
	}
	defer c.Close()
	m := &netMixer{c: c, session: 0x53ab, heard: time.Now(), st: State{Stills: noStills()}, made: make(chan readyPicture, 1)}
	in := make(chan []byte, 64)
	done := make(chan struct{})
	defer close(done)
	go func() {
		defer close(in)
		for {
			b := make([]byte, 2048)
			n, err := c.Read(b)
			if err != nil {
				select {
				case <-done:
					return
				case <-time.After(repeat): // nobody listens there now: it may be starting
					if ctx.Err() != nil {
						return
					}
					continue
				}
			}
			select {
			case in <- b[:n]:
			case <-done:
				return
			}
		}
	}()
	hello := Packet(FlagNew, m.session, 0, 0, []byte{1, 0, 0, 0, 0, 0, 0, 0})
	hello[9] = 0x3a
	_, _ = c.Write(hello)
	greeted := time.Now()
	var told State
	t := time.NewTicker(repeat / 2)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case b, ok := <-in:
			if !ok {
				return ErrLost
			}
			m.take(b, time.Now())
		case o := <-orders:
			if m.whole && o.fits(&m.st) {
				m.order(o)
			}
		case p := <-m.made:
			m.load(p)
		case now := <-t.C:
			switch {
			case now.Sub(m.heard) > quiet && m.whole:
				return ErrLost
			case now.Sub(m.heard) > quiet:
				return ErrNone
			case m.last == 0 && !m.whole && now.Sub(greeted) > 5*repeat:
				greeted = now
				_, _ = c.Write(hello)
			}
			m.again(now, false)
			m.late(now)
		}
		if m.whole && !same(told, m.st) {
			told = m.st.clone()
			tell(told)
		}
	}
}

func same(a, b State) bool {
	return a.Model == b.Model && a.Program == b.Program && a.Preview == b.Preview && a.Moving == b.Moving && slices.Equal(a.Inputs, b.Inputs) && slices.Equal(a.Sounds, b.Sounds) &&
		a.Stills.Room == b.Stills.Room && a.Stills.Chosen == b.Stills.Chosen && a.Stills.Over == b.Stills.Over && a.Stills.Sending == b.Stills.Sending && a.Stills.Failed == b.Stills.Failed && slices.Equal(a.Stills.Kept, b.Stills.Kept)
}

func (s State) clone() State {
	s.Inputs, s.Sounds, s.Stills.Kept = slices.Clone(s.Inputs), slices.Clone(s.Sounds), slices.Clone(s.Stills.Kept)
	return s
}

func (m *netMixer) take(b []byte, now time.Time) {
	if len(b) < Head || int(binary.BigEndian.Uint16(b)&0x7ff) != len(b) {
		return
	}
	flags, id := b[0]>>3, binary.BigEndian.Uint16(b[10:])
	m.session, m.heard = binary.BigEndian.Uint16(b[2:]), now
	if flags&FlagNew != 0 {
		m.last = id
		m.seen()
		return
	}
	if flags&FlagAsk != 0 {
		m.again(now, true)
	}
	if flags&FlagSeen != 0 {
		upTo := binary.BigEndian.Uint16(b[4:])
		m.flying = slices.DeleteFunc(m.flying, func(s sent) bool { return (upTo-s.id)%most < most/2 })
		for len(m.waiting) > 0 && len(m.flying) < window {
			m.fly(m.waiting[0])
			m.waiting = m.waiting[1:]
		}
	}
	if flags&FlagAck == 0 {
		return
	}
	switch {
	case id == (m.last+1)%most:
		m.last = id
		m.seen()
		Commands(b[Head:], m.learn)
	case (m.last-id)%most < most/2:
		m.seen() // it did not get the answer
	} // one is missing: the mixer sends it again
}

func (m *netMixer) seen() { _, _ = m.c.Write(Packet(FlagSeen, m.session, m.last, 0, nil)) }

func (m *netMixer) again(now time.Time, all bool) {
	for i := range m.flying {
		if s := &m.flying[i]; all || now.Sub(s.at) > repeat {
			s.at = now
			_, _ = m.c.Write(Packet(FlagAck|FlagOld, m.session, 0, s.id, s.body))
		}
	}
}

func text(b []byte) string {
	b, _, _ = bytes.Cut(b, []byte{0})
	return strings.TrimSpace(strings.ToValidUTF8(string(b), ""))
}

// learn takes what the mixer tells. Only its first row counts: the small ones have no other.
func (m *netMixer) learn(name string, d []byte) {
	u16 := func(at int) int { return int(binary.BigEndian.Uint16(d[at:])) }
	switch {
	case name == "_pin" && len(d) >= 40:
		m.st.Model = text(d[:40])
	case name == "InPr" && len(d) >= 36:
		if d[35]&1 == 0 { // it cannot go on air
			return
		}
		x := Input{ID: u16(0), Name: text(d[2:22]), Camera: d[32] == 0, Kind: map[byte]string{1: Black, 4: Still}[d[32]]}
		if x.Name == "" {
			x.Name = text(d[22:26])
		}
		if i := slices.IndexFunc(m.st.Inputs, func(o Input) bool { return o.ID == x.ID }); i >= 0 {
			m.st.Inputs[i] = x
		} else {
			m.st.Inputs = append(m.st.Inputs, x)
		}
		m.st.Sounds = sounds(m.sources, m.st.Inputs)
	case name == "PrgI" && len(d) >= 4 && d[0] == 0:
		m.st.Program = u16(2)
	case name == "PrvI" && len(d) >= 4 && d[0] == 0:
		m.st.Preview = u16(2)
	case name == "TrPs" && len(d) >= 2 && d[0] == 0:
		m.st.Moving = d[1] != 0
	case name == "InCm":
		m.whole = true
	default:
		m.learnSound(name, d)
		m.learnStills(name, d)
	}
}

func (m *netMixer) order(o Order) {
	var b []byte
	input := []byte{0, 0, byte(o.Input >> 8), byte(o.Input)}
	switch o.Do {
	case Program:
		b = Command("CPgI", input)
	case Preview:
		b = Command("CPvI", input)
	case Cut:
		b = Command("DCut", make([]byte, 4))
	case Auto:
		b = Command("DAut", make([]byte, 4))
	case Hear, Volume:
		if b = m.orderSound(o); b == nil {
			return
		}
	default:
		m.orderStills(o)
		return
	}
	m.send(b)
}

func (m *netMixer) send(b []byte) {
	if len(m.flying) >= window || len(m.waiting) > 0 {
		m.waiting = append(m.waiting, b)
		return
	}
	m.fly(b)
}

func (m *netMixer) fly(b []byte) {
	m.next = (m.next + 1) % most
	m.flying = append(m.flying, sent{id: m.next, body: b, at: time.Now()})
	_, _ = m.c.Write(Packet(FlagAck, m.session, 0, m.next, b))
}
