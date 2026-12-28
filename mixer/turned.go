package mixer

import (
	"bufio"
	"encoding/binary"
	"image"
	"image/color"
	"io"
)

// turned is how a phone held its camera, from 1 (upright) to 8, as its JPEG says; 1 for all the others.
func turned(r io.Reader) int {
	b := bufio.NewReader(r)
	head := make([]byte, 4)
	if _, err := io.ReadFull(b, head[:2]); err != nil || head[0] != 0xff || head[1] != 0xd8 {
		return 1
	}
	for {
		if _, err := io.ReadFull(b, head); err != nil || head[0] != 0xff || head[1] == 0xda {
			return 1
		}
		d := make([]byte, max(int(binary.BigEndian.Uint16(head[2:]))-2, 0))
		if _, err := io.ReadFull(b, d); err != nil {
			return 1
		}
		if head[1] != 0xe1 || len(d) < 14 || string(d[:6]) != "Exif\x00\x00" {
			continue
		}
		d = d[6:]
		var order binary.ByteOrder = binary.BigEndian
		if d[0] == 'I' {
			order = binary.LittleEndian
		}
		at := int(order.Uint32(d[4:]))
		if at < 8 || at+2 > len(d) {
			return 1
		}
		for n, i := int(order.Uint16(d[at:])), 0; i < n; i++ {
			tag := at + 2 + i*12
			if tag+12 > len(d) {
				return 1
			}
			if order.Uint16(d[tag:]) == 0x0112 {
				if v := int(order.Uint16(d[tag+8:])); v >= 1 && v <= 8 {
					return v
				}
				return 1
			}
		}
		return 1
	}
}

// standing is a picture seen as it was taken, without copying it.
type standing struct {
	image.Image
	turn int
}

func upright(p image.Image, turn int) image.Image {
	if turn == 1 {
		return p
	}
	return standing{p, turn}
}

func (s standing) Bounds() image.Rectangle {
	b := s.Image.Bounds()
	if s.turn > 4 {
		return image.Rect(0, 0, b.Dy(), b.Dx())
	}
	return image.Rect(0, 0, b.Dx(), b.Dy())
}

func (s standing) At(x, y int) color.Color {
	b := s.Image.Bounds()
	x, y = s.from(x, y)
	return s.Image.At(b.Min.X+x, b.Min.Y+y)
}

// from says which point of the picture is seen in one.
func (s standing) from(x, y int) (int, int) {
	b := s.Image.Bounds()
	w, h := b.Dx()-1, b.Dy()-1
	switch s.turn {
	case 2:
		x = w - x
	case 3:
		x, y = w-x, h-y
	case 4:
		y = h - y
	case 5:
		x, y = y, x
	case 6:
		x, y = y, h-x
	case 7:
		x, y = w-y, h-x
	case 8:
		x, y = w-y, x
	}
	return x, y
}
