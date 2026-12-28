package mixer

import (
	"image"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The pictures of the mixer in Blackmagic's component.
var (
	iidPool    = windows.GUID{Data1: 0x33D14916, Data2: 0x8E2C, Data3: 0x46CC, Data4: [8]byte{0xA6, 0x3B, 0x2C, 0x92, 0x13, 0xA5, 0x72, 0xC1}}
	iidPlayers = windows.GUID{Data1: 0xE910816F, Data2: 0x59CB, Data3: 0x4224, Data4: [8]byte{0xA7, 0x7F, 0x06, 0xDE, 0x3D, 0x23, 0x22, 0x75}}
	iidKeys    = windows.GUID{Data1: 0xAF65039F, Data2: 0xC4D0, Data3: 0x4C85, Data4: [8]byte{0x8C, 0xB0, 0xAE, 0x06, 0x0E, 0xDD, 0xC0, 0xB9}}

	lockTable, sentTable [4]uintptr
)

const (
	poolStills = 3
	poolFrame  = 6

	stillCount    = 3 // of its stills
	stillValid    = 4
	stillName     = 5
	stillDrop     = 8
	stillLock     = 9
	stillUnlock   = 10
	stillUpload   = 11
	stillStop     = 13
	stillProgress = 14
	stillListen   = 15
	stillLeave    = 16

	frameRow   = 5
	frameBytes = 7

	playerGet = 3
	playerSet = 4

	keyCut     = 4 // of the downstream key
	keyFill    = 6
	keyOnAir   = 13
	keyAuto    = 15
	keyMoving  = 17
	keyPremult = 22

	pixelARGB   = 0x61726762 // 'argb'
	sourceStill = 0x736D7073 // 'smps'
	sentWell    = 0x636D7074 // 'cmpt'
)

// store are the pictures of the mixer, its first media player and its first downstream key. Any of them may be missing.
type store struct {
	pool, stills, player, key *object
	lock, ear                 *ear
	up                        *going
	i                         int
	asked                     time.Time // to come or to go
}

// going is a picture on its way.
type going struct {
	o     Order
	n     int
	made  chan *image.RGBA // when it is ready; nothing if it is no picture
	p     *image.RGBA
	frame *object
	at    time.Time
	done  float64
}

func openStore(sw *object) *store {
	s := &store{lock: &ear{table: &lockTable}, ear: &ear{table: &sentTable}}
	if sw.call(0, uintptr(unsafe.Pointer(&iidPool)), uintptr(unsafe.Pointer(&s.pool))) == 0 && s.pool != nil {
		s.pool.call(poolStills, uintptr(unsafe.Pointer(&s.stills)))
	}
	if s.stills != nil {
		s.stills.call(stillListen, uintptr(unsafe.Pointer(s.ear)))
	}
	sw.each(&iidPlayers, func(o *object) bool { s.player = o; return false })
	sw.each(&iidKeys, func(o *object) bool { s.key = o; return false })
	return s
}

func (s *store) close() {
	if s.stills != nil {
		if s.up != nil {
			s.stills.call(stillStop)
			s.end()
		}
		s.stills.call(stillLeave, uintptr(unsafe.Pointer(s.ear)))
	}
	for _, o := range []*object{s.stills, s.pool, s.player, s.key} {
		if o != nil {
			o.call(release)
		}
	}
}

// end leaves the store for others.
func (s *store) end() {
	if s.up.p != nil { // it was asked for
		s.stills.call(stillUnlock, uintptr(unsafe.Pointer(s.lock)))
	}
	if s.up.frame != nil {
		s.up.frame.call(release)
	}
	s.up = nil
}

// look says how the pictures are, and goes on with the one that is being sent.
func (s *store) look(st *State) {
	s.i++
	if s.stills == nil {
		return
	}
	if s.up != nil {
		s.follow(st)
	}
	if s.i%5 != 1 {
		return
	}
	x := &st.Stills
	var n uint32
	s.stills.call(stillCount, uintptr(unsafe.Pointer(&n)))
	x.Room = int(n)
	for i := range x.Room {
		var there int32
		name := ""
		if s.stills.call(stillValid, uintptr(i), uintptr(unsafe.Pointer(&there))); there != 0 {
			var p *uint16
			if s.stills.call(stillName, uintptr(i), uintptr(unsafe.Pointer(&p))) == 0 && p != nil {
				name = strings.TrimSpace(windows.UTF16PtrToString(p))
				procSysFree.Call(uintptr(unsafe.Pointer(p)))
			}
		}
		x.set(i, there != 0, name)
	}
	x.Chosen = -1
	if s.player != nil {
		var kind, at uint32
		if s.player.call(playerGet, uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&at))) == 0 && kind == sourceStill {
			x.Chosen = int(at)
		}
	}
	if s.key != nil {
		var on int32
		s.key.call(keyOnAir, uintptr(unsafe.Pointer(&on)))
		x.Over = on != 0
	}
}

func (s *store) follow(st *State) {
	x, u := &st.Stills, s.up
	fail := func() { s.end(); x.Sending, x.Failed = -1, true }
	if u.p == nil {
		select {
		case u.p = <-u.made:
			if u.p == nil {
				fail()
				return
			}
			u.at = time.Now()
			s.stills.call(stillLock, uintptr(unsafe.Pointer(s.lock)))
		default:
		}
		return
	}
	if u.frame == nil {
		switch {
		case s.lock.gone.Load() != 0:
			if !s.upload() {
				fail()
			}
		case time.Since(u.at) > giveUp: // another program has it
			fail()
		}
		return
	}
	switch s.ear.gone.Load() {
	case 0:
		var part float64
		s.stills.call(stillProgress, uintptr(unsafe.Pointer(&part)))
		if part != u.done {
			u.done, u.at = part, time.Now()
		}
		x.Sending = min(max(int(part*100), 0), 100)
		if time.Since(u.at) > giveUp {
			s.stills.call(stillStop)
			fail()
		}
	case sentWell:
		s.end()
		x.Sending = -1
		if !st.StillSeen() { // it is what comes next
			s.choose(u.n)
		}
	default:
		fail()
	}
}

func (s *store) upload() bool {
	u := s.up
	if s.pool.call(poolFrame, pixelARGB, wide, tall, uintptr(unsafe.Pointer(&u.frame))) != 0 || u.frame == nil {
		return false
	}
	row := int(u.frame.call(frameRow))
	var at *byte
	if u.frame.call(frameBytes, uintptr(unsafe.Pointer(&at))) != 0 || at == nil || row < wide*4 {
		return false
	}
	to := unsafe.Slice(at, row*tall)
	for y := range tall {
		from, line := u.p.Pix[y*u.p.Stride:], to[y*row:]
		for i := 0; i < wide*4; i += 4 {
			line[i], line[i+1], line[i+2], line[i+3] = from[i+2], from[i+1], from[i], from[i+3]
		}
	}
	name, err := windows.UTF16PtrFromString(shortName(strings.ReplaceAll(u.o.Name, "\x00", "")))
	if err != nil {
		return false
	}
	b, _, _ := procSysAlloc.Call(uintptr(unsafe.Pointer(name)))
	defer procSysFree.Call(b)
	s.ear.gone.Store(0)
	u.at = time.Now()
	return s.stills.call(stillUpload, uintptr(u.n), b, uintptr(unsafe.Pointer(u.frame))) == 0
}

func (s *store) choose(n int) {
	if s.player != nil {
		s.player.call(playerSet, sourceStill, uintptr(n))
	}
}

func (s *store) order(o Order, st *State) {
	x := &st.Stills
	switch o.Do {
	case Load:
		if s.stills == nil || s.up != nil {
			return
		}
		n := x.Free()
		s.lock.gone.Store(0)
		if n < 0 {
			x.Failed = true
			return
		}
		s.up = &going{o: o, n: n, made: make(chan *image.RGBA, 1)}
		x.Sending, x.Failed = 0, false
		go func(made chan *image.RGBA) { // a large one takes seconds, and the cameras cannot wait for it
			p, _ := Picture(o.File, o.Where, o.Size)
			made <- p
		}(s.up.made)
	case Choose:
		s.choose(o.Input)
	case Drop:
		if s.stills != nil {
			s.stills.call(stillDrop, uintptr(o.Input))
		}
	case Over:
		var on, moving int32
		if s.key == nil {
			return
		}
		s.key.call(keyOnAir, uintptr(unsafe.Pointer(&on)))
		s.key.call(keyMoving, uintptr(unsafe.Pointer(&moving)))
		if (on != 0) == o.On || moving != 0 || time.Since(s.asked) < 300*time.Millisecond { // asked twice, it would come and go
			return
		}
		if o.On { // it may be showing another thing
			s.key.call(keyFill, firstPlayer)
			s.key.call(keyCut, firstKey)
			s.key.call(keyPremult, 1)
		}
		s.asked = time.Now()
		s.key.call(keyAuto)
	}
}
