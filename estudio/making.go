package estudio

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"nodo/estudio/film"
)

// films are the videos that the page of the graphics cannot play: they are made again for it, with what is see-through in
// them. It is how the editing programs write an animation without background.
var films = []string{".mov", ".mkv", ".avi", ".m4v", ".ts"}

// Making is an animation that is being made for the graphics.
type Making struct {
	Name    string `json:"name"`
	Percent int    `json:"percent"`
}

// making is one after another: each takes half of the computer. s.mu is held to look at it.
type making struct {
	turn chan struct{}
	now  *Making
	stop context.CancelFunc
}

// AddMedia brings files to the library, for the graphic that is being made.
func (s *Studio) AddMedia(files []string) ([]Item, error) {
	out := []Item{}
	for _, f := range files {
		var it Item
		var err error
		if ext := strings.ToLower(filepath.Ext(f)); slices.Contains(films, ext) {
			it, err = s.make(f)
		} else {
			it, err = media(f, s.graphicsDir())
		}
		if err != nil {
			return out, err
		}
		out = append(out, it)
	}
	return out, nil
}

// make leaves in the library a film that the page can play.
func (s *Studio) make(from string) (Item, error) {
	if !filepath.IsAbs(from) || s.opt.Film == nil {
		return Item{}, ErrFile
	}
	if st, err := os.Stat(from); err != nil || st.IsDir() {
		return Item{}, ErrNotFound
	}
	select {
	case s.making.turn <- struct{}{}:
	case <-s.stop:
		return Item{}, ErrStopped
	}
	defer func() { <-s.making.turn }()
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() {
		select {
		case <-s.stop:
			stop()
		case <-ctx.Done():
		}
	}()
	it := Item{File: random(12) + ".webm", Name: strings.TrimSuffix(filepath.Base(from), filepath.Ext(from)), Video: true, Seconds: 8}
	show := func(n int) {
		s.mu.Lock()
		s.making.now, s.making.stop = &Making{Name: it.Name, Percent: n}, stop
		s.mu.Unlock()
	}
	show(0)
	defer func() {
		s.mu.Lock()
		s.making.now, s.making.stop = nil, nil
		s.mu.Unlock()
	}()
	if os.MkdirAll(s.graphicsDir(), 0o700) != nil {
		return Item{}, ErrOpen
	}
	to := filepath.Join(s.graphicsDir(), it.File)
	err := film.Child(s.opt.Film(ctx, from, to, filmTurn(from)), show)
	if err == nil {
		return it, nil
	}
	_ = os.Remove(to)
	switch {
	case ctx.Err() != nil:
		return Item{}, ErrStopped
	case errors.Is(err, film.ErrLong):
		return Item{}, ErrLong
	case errors.Is(err, film.ErrRead):
		return Item{}, ErrFile
	}
	return Item{}, ErrOpen
}

// StopMaking leaves the animation that is being made.
func (s *Studio) StopMaking() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.making.stop != nil {
		s.making.stop()
	}
}

// What a picture that moves is, for the engine only opens those that are still.
const (
	stillPicture = iota
	movingPNG    // it is read as a video
	movingWebP   // only a page plays it
)

// movesIn looks at the beginning of a picture, whatever its name says.
func movesIn(file string) int {
	f, err := os.Open(file)
	if err != nil {
		return stillPicture
	}
	defer f.Close()
	var h [21]byte
	if _, err := io.ReadFull(f, h[:]); err != nil {
		return stillPicture
	}
	if string(h[:4]) == "RIFF" && string(h[8:16]) == "WEBPVP8X" && h[20]&2 != 0 {
		return movingWebP
	}
	if !bytes.Equal(h[:8], []byte("\x89PNG\r\n\x1a\n")) {
		return stillPicture
	}
	for at, n := int64(8), 0; n < 1000; n++ { // what says that it moves comes before the picture
		var c [8]byte
		if _, err := f.ReadAt(c[:], at); err != nil || string(c[4:]) == "IDAT" {
			return stillPicture
		}
		if string(c[4:]) == "acTL" {
			return movingPNG
		}
		at += 12 + int64(binary.BigEndian.Uint32(c[:]))
	}
	return stillPicture
}
