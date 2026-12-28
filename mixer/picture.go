package mixer

import (
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// The picture of the mixer. Those of its store have the size of its video: Full HD in all but the ones of 4K, that enlarge it.
const (
	wide = 1920
	tall = 1080
)

// Where a picture goes when it does not fill the screen.
const (
	WhereFull        = "full"
	WhereCenter      = "center"
	WhereTopLeft     = "topleft"
	WhereTopRight    = "topright"
	WhereBottomLeft  = "bottomleft"
	WhereBottomRight = "bottomright"
)

var ErrPicture = errors.New("picture")

const (
	mostFile   = 64 << 20
	mostPixels = 64 << 20 // more would take too much memory from a small computer
	margin     = 60       // from the borders, so that no television cuts it
)

// CheckPicture says whether a file is a picture, without opening it whole.
func CheckPicture(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return ErrPicture
	}
	defer f.Close()
	if i, err := f.Stat(); err != nil || i.IsDir() || i.Size() > mostFile {
		return ErrPicture
	}
	if c, _, err := image.DecodeConfig(f); err != nil || c.Width < 1 || c.Height < 1 || c.Width*c.Height > mostPixels {
		return ErrPicture
	}
	return nil
}

// Picture opens a file as the mixer takes it: with the size of its video, nothing where the picture does not reach, and each
// colour already multiplied by how much it covers. Size is its width, in hundredths of the screen.
func Picture(file, where string, size int) (out *image.RGBA, err error) {
	defer func() { // a file made to break its reader cannot end the program that is on air
		if recover() != nil {
			out, err = nil, ErrPicture
		}
	}()
	if err := CheckPicture(file); err != nil {
		return nil, err
	}
	p, err := open(file)
	if err != nil {
		return nil, err
	}
	out = image.NewRGBA(image.Rect(0, 0, wide, tall))
	at := place(p.Bounds().Dx(), p.Bounds().Dy(), where, size)
	if at.Size() == p.Bounds().Size() {
		draw.Draw(out, at, p, p.Bounds().Min, draw.Src)
	} else {
		draw.CatmullRom.Scale(out, at, p, p.Bounds(), draw.Src, nil)
	}
	return out, nil
}

// open reads a picture, and gives it as it was taken.
func open(file string) (image.Image, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, ErrPicture
	}
	defer f.Close()
	turn := turned(f)
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, ErrPicture
	}
	p, _, err := image.Decode(f)
	if err != nil {
		return nil, ErrPicture
	}
	return upright(p, turn), nil
}

// place says where a picture of w by h goes, whole and without changing its shape.
func place(w, h int, where string, size int) image.Rectangle {
	room := image.Pt(wide, tall)
	if where != WhereFull {
		room.X, room.Y = wide*min(max(size, 5), 100)/100, tall
		if where != WhereCenter {
			room.X, room.Y = min(room.X, wide-2*margin), tall-2*margin
		}
	}
	to := image.Pt(room.X, room.X*h/w)
	if to.Y > room.Y {
		to = image.Pt(room.Y*w/h, room.Y)
	}
	to.X, to.Y = max(to.X, 1), max(to.Y, 1)
	at := image.Pt((wide-to.X)/2, (tall-to.Y)/2)
	switch where {
	case WhereTopLeft, WhereBottomLeft:
		at.X = margin
	case WhereTopRight, WhereBottomRight:
		at.X = wide - margin - to.X
	}
	switch where {
	case WhereTopLeft, WhereTopRight:
		at.Y = margin
	case WhereBottomLeft, WhereBottomRight:
		at.Y = tall - margin - to.Y
	}
	return image.Rectangle{Min: at, Max: at.Add(to)}
}
