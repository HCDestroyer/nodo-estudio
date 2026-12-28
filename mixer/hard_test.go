package mixer_test

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nodo/estudio/mixer"
	"nodo/estudio/mixer/sim"
)

func pretend(t *testing.T, lose int) *sim.Mixer {
	t.Helper()
	m, err := sim.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	m.Lose = lose
	return m
}

// A large picture is made ready while the cameras keep changing at once.
func TestTheCamerasDoNotWaitForAPicture(t *testing.T) {
	big := image.NewRGBA(image.Rect(0, 0, 8000, 6000))
	noise := rand.New(rand.NewPCG(1, 1))
	for i := range big.Pix {
		big.Pix[i] = byte(noise.Uint32())
	}
	file := filepath.Join(t.TempDir(), "big.jpg")
	var b bytes.Buffer
	if err := jpeg.Encode(&b, big, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	d := open(t, pretend(t, 0).Addr())
	d.until(t, "its store", func(s mixer.State) bool { return s.Stills.Room == sim.Room })
	d.orders <- mixer.Order{Do: mixer.Load, File: file, Name: "Grande", Where: mixer.WhereFull}
	began, worst, cuts := time.Now(), time.Duration(0), 0
	done := func() bool { d.mu.Lock(); defer d.mu.Unlock(); return len(d.st.Stills.Kept) == 1 }
	for n := 0; !done(); n++ {
		if time.Since(began) > 40*time.Second {
			t.Fatal("the picture did not arrive")
		}
		to, asked := 1+n%4, time.Now()
		d.orders <- mixer.Order{Do: mixer.Program, Input: to}
		d.until(t, "the camera", func(s mixer.State) bool { return s.Program == to })
		worst = max(worst, time.Since(asked))
		cuts++
	}
	t.Logf("%d cuts in %v, the slowest in %v", cuts, time.Since(began).Round(time.Millisecond), worst.Round(time.Millisecond))
	if worst > 400*time.Millisecond || cuts < 20 {
		t.Errorf("a cut waited %v", worst)
	}
}

// Thousands of orders without order, some about things that do not exist, by a network that loses: at the end the mixer is
// where it was asked, and the pictures of others are where they were.
func TestAStormOfOrders(t *testing.T) {
	for lose, orders := range map[int]int{0: 3000, 7: 500} {
		m := pretend(t, lose)
		m.Keep(0, "De otro")
		m.Keep(5, "Otra")
		d := open(t, m.Addr())
		d.until(t, "its pictures", func(s mixer.State) bool { return len(s.Stills.Kept) == 2 })
		r := rand.New(rand.NewPCG(3, uint64(lose)))
		strange := []int{-1, 20, 21, 255, 256, 261, 512, 65536, 65537, 1 << 30}
		hows := []string{mixer.SoundOff, mixer.SoundOn, mixer.SoundFollow, "", "x"}
		db := 0.0
		for range orders {
			o := []mixer.Order{
				{Do: mixer.Program, Input: 1 + r.IntN(4)}, {Do: mixer.Preview, Input: 1 + r.IntN(4)}, {Do: mixer.Cut},
				{Do: mixer.Hear, Input: 1 + r.IntN(4), How: hows[r.IntN(len(hows))]}, {Do: mixer.Volume, Input: 1 + r.IntN(4), DB: db - r.Float64()*40},
				{Do: mixer.Drop, Input: strange[r.IntN(len(strange))]}, {Do: mixer.Choose, Input: strange[r.IntN(len(strange))]},
				{Do: mixer.Program, Input: 65536 + r.IntN(4)}, {Do: mixer.Over, On: r.IntN(2) == 0}, {Do: "nothing"}, {Do: mixer.Load, File: "none"},
			}[r.IntN(11)]
			d.orders <- o
		}
		d.orders <- mixer.Order{Do: mixer.Program, Input: 3}
		d.orders <- mixer.Order{Do: mixer.Preview, Input: 2}
		for i := 1; i <= 4; i++ {
			d.orders <- mixer.Order{Do: mixer.Hear, Input: i, How: mixer.SoundFollow}
		}
		d.until(t, "the last things asked", func(s mixer.State) bool {
			for _, x := range s.Sounds {
				if x.Input <= 4 && x.How != mixer.SoundFollow {
					return false
				}
			}
			return s.Program == 3 && s.Preview == 2 && !s.Moving && len(s.Sounds) > 0
		})
		d.until(t, "the pictures of others", func(s mixer.State) bool {
			k := s.Stills.Kept
			return len(k) == 2 && k[0] == mixer.Kept{N: 0, Name: "De otro"} && k[1] == mixer.Kept{N: 5, Name: "Otra"}
		})
		d.stop()
	}
}

// It goes away while a picture is on its way: when it is back everything works, and nothing is left half way. Then it is
// filled, and one more is refused without touching any.
func TestThePictureThatWasCut(t *testing.T) {
	noise := rand.New(rand.NewPCG(1, 2))
	file := save(t, 1920, 1080, func(x, y int) color.Color {
		if y < 300 {
			return color.NRGBA{uint8(noise.Uint32()), uint8(x), uint8(y), 255}
		}
		return color.NRGBA{0, 0, 255, 255}
	})
	m := pretend(t, 0)
	d := open(t, m.Addr())
	d.until(t, "its store", func(s mixer.State) bool { return s.Stills.Room == sim.Room })
	d.orders <- mixer.Order{Do: mixer.Load, File: file, Name: "Cortada", Where: mixer.WhereFull}
	d.until(t, "some of it", func(s mixer.State) bool { return s.Stills.Sending > 5 && s.Stills.Sending < 90 })
	m.Mute(true)
	if err := <-d.end; err != mixer.ErrLost {
		t.Fatalf("%v", err)
	}
	m.Mute(false)
	d = open(t, m.Addr())
	d.until(t, "it is back", func(s mixer.State) bool {
		return s.Stills.Room == sim.Room && s.Stills.Sending == -1 && len(s.Stills.Kept) == 0
	})
	small := save(t, 64, 64, func(x, y int) color.Color { return color.NRGBA{0, uint8(x * 4), 0, 255} })
	for n := range sim.Room {
		d.orders <- mixer.Order{Do: mixer.Load, File: small, Name: "ñandú 🎉", Where: mixer.WhereTopLeft, Size: 10}
		d.until(t, "one more", func(s mixer.State) bool { return len(s.Stills.Kept) == n+1 && s.Stills.Sending == -1 })
	}
	d.orders <- mixer.Order{Do: mixer.Load, File: small, Name: "No cabe", Where: mixer.WhereTopLeft, Size: 10}
	d.until(t, "it is full", func(s mixer.State) bool {
		return s.Stills.Failed && len(s.Stills.Kept) == sim.Room && s.Stills.Kept[7].Name == "ñandú 🎉"
	})
}

// Files that are not what they say, and the photo of a phone, that says how it was held.
func TestStrangePictures(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, b []byte) string {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
	whole, err := os.ReadFile(save(t, 300, 200, func(x, y int) color.Color { return color.NRGBA{uint8(x), uint8(y), 9, 255} }))
	if err != nil {
		t.Fatal(err)
	}
	huge := bytes.Clone(whole[:33]) // only its head: it says that it measures 60000 by 60000
	binary.BigEndian.PutUint32(huge[16:], 60000)
	binary.BigEndian.PutUint32(huge[20:], 60000)
	binary.BigEndian.PutUint32(huge[29:], crc32.ChecksumIEEE(huge[12:29]))
	for name, b := range map[string][]byte{"empty.png": nil, "half.png": whole[:len(whole)/2], "head.png": whole[:20], "huge.png": huge, "text.jpg": []byte("hola"), "start.jpg": {0xff, 0xd8, 0xff, 0xe1, 0, 0}, "start.gif": []byte("GIF89a\xff\xff\xff\xff\x80\x00\x00"), "start.webp": []byte("RIFF\xff\xff\xff\xffWEBPVP8L\xff\xff\xff\xff/")} {
		if _, err := mixer.Picture(write(name, b), mixer.WhereFull, 0); err != mixer.ErrPicture {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := mixer.Picture(dir, mixer.WhereFull, 0); err != mixer.ErrPicture {
		t.Errorf("a folder: %v", err)
	}

	// Red on its left half, as the camera gave it. Each way of holding it takes the red to another side.
	p := image.NewRGBA(image.Rect(0, 0, 1600, 900))
	for y := range 900 {
		for x := range 1600 {
			c := color.RGBA{0, 0, 255, 255}
			if x < 800 {
				c = color.RGBA{255, 0, 0, 255}
			}
			p.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, p, nil); err != nil {
		t.Fatal(err)
	}
	for turn, red := range map[byte]image.Point{1: {300, 540}, 2: {1600, 540}, 3: {1600, 540}, 4: {300, 540}, 5: {960, 200}, 6: {960, 200}, 7: {960, 880}, 8: {960, 880}} {
		exif := append([]byte("\xff\xe1\x00\x22Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00"), turn, 0, 0, 0, 0, 0, 0, 0)
		out, err := mixer.Picture(write("phone.jpg", append(append([]byte{0xff, 0xd8}, exif...), b.Bytes()[2:]...)), mixer.WhereFull, 0)
		if err != nil {
			t.Errorf("%d: %v", turn, err)
			continue
		}
		other := image.Pt(1919-red.X, 1079-red.Y)
		if r, o := out.RGBAAt(red.X, red.Y), out.RGBAAt(other.X, other.Y); r.R < 200 || o.B < 200 {
			t.Errorf("held %d: %v and %v", turn, r, o)
		}
		if side := out.RGBAAt(100, 540).A == 0; side != (turn > 4) {
			t.Errorf("held %d: it is not standing", turn)
		}
	}
}
