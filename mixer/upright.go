package mixer

import (
	"image"
	"image/draw"
	"image/jpeg"
	"os"
	"path/filepath"
)

// Turned says whether a photograph has to be turned to be seen as it was taken.
func Turned(file string) bool {
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	return turned(f) != 1
}

// Upright writes a photograph as it was taken, in its size, in another file.
func Upright(file, to string) (err error) {
	defer func() { // as in Picture
		if recover() != nil {
			err = ErrPicture
		}
	}()
	if err := CheckPicture(file); err != nil {
		return err
	}
	p, err := open(file)
	if err != nil {
		return err
	}
	b := p.Bounds()
	out := image.NewRGBA(b)
	if s, ok := p.(standing); ok {
		flat := image.NewRGBA(image.Rect(0, 0, s.Image.Bounds().Dx(), s.Image.Bounds().Dy()))
		draw.Draw(flat, flat.Rect, s.Image, s.Image.Bounds().Min, draw.Src)
		for y := range b.Dy() {
			for x := range b.Dx() {
				i, j := s.from(x, y)
				copy(out.Pix[y*out.Stride+x*4:][:4], flat.Pix[j*flat.Stride+i*4:][:4])
			}
		}
	} else {
		draw.Draw(out, b, p, b.Min, draw.Src)
	}
	f, err := os.CreateTemp(filepath.Dir(to), "*.part")
	if err != nil {
		return err
	}
	part := f.Name()
	err = jpeg.Encode(f, out, &jpeg.Options{Quality: 95})
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(part, to)
	}
	if err != nil {
		_ = os.Remove(part)
	}
	return err
}
