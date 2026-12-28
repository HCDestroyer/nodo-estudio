package estudio

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"nodo/estudio/mixer"
)

// photos are the photographs of a telephone put upright: it writes in the file how it was held, and the engine does not look at it.
// The one of the person is never touched.
type photos struct {
	dir    string
	making sync.Map // file: whether it is being made, or could not be
}

const photoStays = 60 * 24 * time.Hour // without being used

// ready gives the file to open. ok is false when it still has to be made.
func (p *photos) ready(file string) (upright string, ok bool) {
	st, err := os.Stat(file)
	if err != nil || !mixer.Turned(file) {
		return file, true
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%d|%d", file, st.Size(), st.ModTime().UnixNano()))
	upright = filepath.Join(p.dir, fmt.Sprintf("%x.jpg", sum[:12]))
	if _, err := os.Stat(upright); err != nil {
		return upright, false
	}
	now := time.Now()
	_ = os.Chtimes(upright, now, now)
	return upright, true
}

// open gives the file to open, and makes it if it is not there: a second for a big one. What cannot be made is seen as it is.
func (p *photos) open(file string) string {
	to, ok := p.ready(file)
	if ok {
		return to
	}
	if os.MkdirAll(p.dir, 0o755) != nil || mixer.Upright(file, to) != nil {
		return file
	}
	return to
}

// soon makes it without waiting. It says whether there is nothing to wait for.
func (p *photos) soon(file string) bool {
	if _, ok := p.ready(file); ok {
		return true
	}
	done, busy := p.making.LoadOrStore(file, false)
	if !busy {
		go func() { p.open(file); p.making.Store(file, true) }()
		return false
	}
	return done.(bool)
}

// tidy takes away those that nobody uses.
func (p *photos) tidy() {
	all, _ := filepath.Glob(filepath.Join(p.dir, "*.jpg"))
	for _, f := range all {
		if st, err := os.Stat(f); err == nil && time.Since(st.ModTime()) > photoStays {
			_ = os.Remove(f)
		}
	}
}
