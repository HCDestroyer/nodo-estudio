package estudio

import (
	"encoding/binary"
	"io"
	"math"
	"os"
)

// filmTurn says how much a video has to be turned to be seen as it was taken, clockwise: 0, 90, 180 or 270. A telephone always
// films lying down, and writes in the file how it was held; the engine does not look at it.
func filmTurn(file string) int {
	f, err := os.Open(file)
	if err != nil {
		return 0
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0
	}
	return turnIn(f, 0, st.Size(), 0)
}

// turnIn looks for the picture in the boxes of an MP4 or a MOV, that are one inside another.
func turnIn(f io.ReaderAt, at, end int64, deep int) int {
	for n := 0; at+8 <= end && n < 4096; n++ {
		var h [16]byte
		if _, err := f.ReadAt(h[:8], at); err != nil {
			return 0
		}
		size, head := int64(binary.BigEndian.Uint32(h[:])), int64(8)
		switch size {
		case 0: // up to the end
			size = end - at
		case 1: // a long one
			if _, err := f.ReadAt(h[8:], at+8); err != nil {
				return 0
			}
			size, head = int64(binary.BigEndian.Uint64(h[8:])), 16
		}
		if size < head || size > end-at {
			return 0
		}
		switch string(h[4:8]) {
		case "moov", "trak":
			if deep < 2 {
				if t := turnIn(f, at+head, at+size, deep+1); t != 0 {
					return t
				}
			}
		case "tkhd":
			return turnOf(f, at+head, size-head)
		}
		at += size
	}
	return 0
}

// turnOf reads the header of a track. Those of sound have no width.
func turnOf(f io.ReaderAt, at, size int64) int {
	b := make([]byte, min(size, 96))
	if _, err := f.ReadAt(b, at); err != nil || len(b) < 84 {
		return 0
	}
	m := 40 // where its matrix is
	if b[0] == 1 {
		m = 52
	}
	if len(b) < m+44 || binary.BigEndian.Uint32(b[m+36:]) == 0 {
		return 0
	}
	n := func(i int) float64 { return float64(int32(binary.BigEndian.Uint32(b[m+i*4:]))) }
	turn := int(math.Round(math.Atan2(n(1), n(0)) * 180 / math.Pi))
	if turn = (turn + 360) % 360; turn%90 != 0 {
		return 0
	}
	return turn
}
