package mixer

import (
	"bytes"
	"net"
	"testing"
	"time"
)

// Whatever comes by the network, the studio stays: it is on air.
func FuzzWhatTheMixerSays(f *testing.F) {
	for _, n := range []string{"_pin", "InPr", "PrgI", "PrvI", "TrPs", "InCm", "_mpl", "MPfe", "MPCE", "DskS", "LKOB", "FTCD", "FTDC", "FTDE", "FASP", "FAIP", "FASD", "CFSP"} {
		for _, k := range []int{0, 1, 4, 24, 60} {
			f.Add(Command(n, bytes.Repeat([]byte{1}, k)))
			f.Add(Command(n, bytes.Repeat([]byte{0xff}, k)))
		}
	}
	a, b := net.Pipe()
	f.Cleanup(func() { a.Close(); b.Close() })
	go func() {
		for d := make([]byte, 4096); ; {
			if _, err := b.Read(d); err != nil {
				return
			}
		}
	}()
	f.Fuzz(func(t *testing.T, d []byte) {
		m := &netMixer{c: a, st: State{Stills: noStills()}, made: make(chan readyPicture, 1)}
		m.up = &upload{id: 257, left: bytes.Repeat([]byte{7}, 4000), all: 4000, at: time.Now(), start: time.Now()}
		m.take(Packet(FlagAck, 1, 0, 1, d), time.Now())
		for _, o := range []Order{{Do: Choose, Input: 1}, {Do: Drop, Input: 1}, {Do: Over, On: true}, {Do: Hear, Input: 1, How: SoundOn}, {Do: Volume, Input: 1, DB: -3}} {
			if o.fits(&m.st) {
				m.order(o)
			}
		}
		_ = m.st.clone()
	})
}

func FuzzPictureTurned(f *testing.F) {
	f.Add([]byte("\xff\xd8\xff\xe1\x00\x22Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x06\x00\x00\x00"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if v := turned(bytes.NewReader(b)); v < 1 || v > 8 {
			t.Error(v)
		}
	})
}
