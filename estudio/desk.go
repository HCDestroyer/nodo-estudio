package estudio

import (
	"context"
	"errors"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"nodo/estudio/mixer"
)

// Mixer is the ATEM whose picture comes in by a camera take, to control it from here. The studio works the same without it.
type Mixer struct {
	By      string `json:"by"` // usb or net
	Address string `json:"address,omitempty"`
	// Names are what the lower third says while each of its cameras is chosen, in the place of the take's.
	Names map[int]MixerName `json:"names,omitempty"`
}

type MixerName struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Cues
}

const (
	ByUSB = "usb"
	ByNet = "net"
)

var ErrDesk = errors.New("no mixer")

func (d *Mixer) check() error {
	d.Address = strings.TrimSpace(d.Address)
	switch d.By {
	case ByUSB:
		d.Address = ""
	case ByNet:
		if a, err := netip.ParseAddr(d.Address); err != nil || !a.Is4() || a.IsUnspecified() || a.IsMulticast() {
			if _, err := netip.ParseAddrPort(d.Address); err != nil {
				return ErrInvalid
			}
		}
	default:
		return ErrInvalid
	}
	names := map[int]MixerName{}
	for id, n := range d.Names {
		n.Title, n.Subtitle = strings.TrimSpace(n.Title), strings.TrimSpace(n.Subtitle)
		if len(n.Title) > 120 || len(n.Subtitle) > 120 || len(d.Names) > 64 {
			return ErrInvalid
		}
		n.Cues.tidy()
		if n.Title != "" || n.Subtitle != "" || len(n.Live)+len(n.Next) > 0 {
			names[id] = n
		}
	}
	d.Names = names
	return nil
}

// deskTake is the take that brings the mixer's picture: one at most.
func (s *Settings) deskTake() *Take {
	if i := slices.IndexFunc(s.Takes, func(t Take) bool { return t.Mixer != nil }); i >= 0 {
		return &s.Takes[i]
	}
	return nil
}

// chosen is the camera on air in the mixer, and since when.
type chosen struct {
	input int
	at    time.Time
}

// words are those of the lower third for a take, and since when they are the ones.
func (t *Take) words(c chosen, aired time.Time) (string, string, time.Time) {
	if t.Mixer != nil {
		if n := t.Mixer.Names[c.input]; n.Title != "" {
			if c.at.After(aired) {
				aired = c.at
			}
			return n.Title, n.Subtitle, aired
		}
	}
	return t.Title, t.Subtitle, aired
}

// MixerState is how the mixer is, for the page.
type MixerState struct {
	Take string `json:"take"`
	By   string `json:"by"`
	On   bool   `json:"on"`
	Why  string `json:"why"` // why it is not: none, driver, other or lost
	mixer.State
}

type deskRunner func(ctx context.Context, orders <-chan mixer.Order, tell func(mixer.State)) error

// desk keeps the talk with the mixer.
type desk struct {
	usb deskRunner

	mu     sync.Mutex
	want   *Mixer
	cancel context.CancelFunc
	on     bool
	why    string
	st     mixer.State
	now    chosen
	ours   int       // the last camera that the automation asked for
	hand   time.Time // when a camera that it did not ask for came on air
	orders chan mixer.Order
	wake   chan struct{}
	moved  func() // another camera is on air or comes next
}

func newDesk(usb deskRunner) *desk {
	return &desk{usb: usb, orders: make(chan mixer.Order, 8), wake: make(chan struct{}, 1)}
}

// use takes the settings of the take of the mixer; nil is none.
func (d *desk) use(n *Mixer) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if n == nil && d.want == nil || n != nil && d.want != nil && n.By == d.want.By && n.Address == d.want.Address {
		return
	}
	d.want = nil
	if n != nil {
		d.want = &Mixer{By: n.By, Address: n.Address}
	}
	d.on, d.why, d.st, d.now = false, "", mixer.State{}, chosen{}
	if d.cancel != nil {
		d.cancel()
	}
	select {
	case d.wake <- struct{}{}:
	default:
	}
}

const deskAgain = 2 * time.Second

func (d *desk) run(stop <-chan struct{}) {
	for {
		d.mu.Lock()
		want := d.want
		ctx, cancel := context.WithCancel(context.Background())
		d.cancel = cancel
		d.mu.Unlock()
		var wait <-chan time.Time
		if want != nil {
			end := make(chan struct{})
			go func() {
				select {
				case <-stop:
					cancel()
				case <-end:
				}
			}()
			err := d.talk(ctx, want)
			close(end)
			d.mu.Lock()
			if d.want == want {
				d.on = false
				if err != nil && ctx.Err() == nil {
					d.why = err.Error()
				}
			}
			d.mu.Unlock()
			wait = time.After(deskAgain)
		}
		cancel()
		select {
		case <-stop:
			return
		case <-d.wake:
		case <-wait:
		}
	}
}

func (d *desk) talk(ctx context.Context, want *Mixer) error {
	for len(d.orders) > 0 { // what was asked of another one
		<-d.orders
	}
	tell := func(st mixer.State) {
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.want != want {
			return
		}
		if d.moved != nil && (!d.on || st.Program != d.st.Program || st.Preview != d.st.Preview) {
			go d.moved()
		}
		if !d.on || st.Program != d.st.Program {
			if d.on && st.Program != d.ours {
				d.hand = time.Now()
			}
			d.now = chosen{input: st.Program, at: time.Now()}
		}
		d.on, d.why, d.st = true, "", st
	}
	if want.By == ByNet {
		return mixer.Net(ctx, want.Address, d.orders, tell)
	}
	if d.usb == nil {
		return mixer.ErrDriver
	}
	return d.usb(ctx, d.orders, tell)
}

func (d *desk) order(o mixer.Order) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.on {
		return ErrDesk
	}
	switch o.Do {
	case mixer.Cut, mixer.Auto:
	case mixer.Program, mixer.Preview:
		if !slices.ContainsFunc(d.st.Inputs, func(i mixer.Input) bool { return i.ID == o.Input }) {
			return ErrNotFound
		}
	case mixer.Hear, mixer.Volume:
		i := slices.IndexFunc(d.st.Sounds, func(x mixer.Sound) bool { return x.Input == o.Input })
		if i < 0 {
			return ErrNotFound
		}
		if o.Do == mixer.Hear && o.How != mixer.SoundOff && o.How != mixer.SoundOn && (o.How != mixer.SoundFollow || !d.st.Sounds[i].Follows) {
			return ErrInvalid
		}
	case mixer.Over, mixer.Choose, mixer.Drop, mixer.Load:
		if err := d.still(o); err != nil {
			return err
		}
	default:
		return ErrInvalid
	}
	select {
	case d.orders <- o:
		return nil
	default:
		return ErrBusy
	}
}

// still says whether something can be done with the pictures of the mixer. d.mu is held.
func (d *desk) still(o mixer.Order) error {
	st := &d.st.Stills
	has := slices.ContainsFunc(st.Kept, func(k mixer.Kept) bool { return k.N == o.Input })
	switch o.Do {
	case mixer.Load:
		switch {
		case st.Sending >= 0:
			return ErrBusy
		case st.Free() < 0:
			return ErrFull
		}
	case mixer.Over:
		if o.On && st.Chosen < 0 {
			return ErrNotFound
		}
	case mixer.Drop:
		if has && o.Input == st.Chosen && d.st.StillSeen() {
			return ErrOnAir
		}
		fallthrough
	default:
		if !has {
			return ErrNotFound
		}
	}
	return nil
}

// MixStill does something with the pictures that the mixer keeps: chooses one, empties its place, or puts the chosen one over
// the cameras.
func (s *Studio) MixStill(do string, n int, on bool) error {
	if do == mixer.Load {
		return ErrInvalid
	}
	return s.desk.order(mixer.Order{Do: do, Input: n, On: on})
}

// LoadStill sends a picture of this computer to the mixer. Where and size say how it goes, for the logos.
func (s *Studio) LoadStill(file, name, where string, size int) error {
	if !filepath.IsAbs(file) || mixer.CheckPicture(file) != nil {
		return ErrFile
	}
	return s.desk.order(mixer.Order{Do: mixer.Load, File: file, Name: name, Where: where, Size: size})
}

func (d *desk) chosen() chosen {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.now
}

// look is what is on air in the mixer, whether it is in the middle of a transition, and whether it answers.
func (d *desk) look() (chosen, bool, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.now, d.st.Moving, d.on
}

// byHand says whether somebody changed the camera at the mixer after some moment: also when the automation was changing it at
// that same moment, and won.
func (d *desk) byHand(after time.Time) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.on && d.hand.After(after)
}

// has says whether the mixer has an input.
func (d *desk) has(input int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.on && slices.ContainsFunc(d.st.Inputs, func(i mixer.Input) bool { return i.ID == input })
}

// next is the camera that comes after the one on air, if the mixer says so.
func (d *desk) next() (int, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.st.Preview, d.on && d.st.Preview != d.st.Program
}

// mute is whether the mixer has every input closed: it sends a picture without sound.
func (d *desk) mute() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.on && len(d.st.Sounds) > 0 && !slices.ContainsFunc(d.st.Sounds, func(x mixer.Sound) bool { return x.How != mixer.SoundOff && x.Volume > mixer.Quietest })
}

func (d *desk) state(t *Take) *MixerState {
	if t == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	st := &MixerState{Take: t.ID, By: t.Mixer.By, On: d.on, Why: d.why, State: d.st}
	if st.Inputs == nil {
		st.Inputs = []mixer.Input{}
	}
	if st.Stills.Kept == nil {
		st.Stills.Kept = []mixer.Kept{}
	}
	if st.Sounds == nil {
		st.Sounds = []mixer.Sound{}
	}
	return st
}

// Mix tells the mixer to do something. "take" puts an input on air and leaves in the preview the one that was there, so a
// cut goes back to it; "fade" does the same with the transition of the mixer.
func (s *Studio) Mix(do string, input int) error { return s.desk.mix(do, input) }

// MixSound opens or closes the sound of an input of the mixer, or changes its volume, in dB.
func (s *Studio) MixSound(input int, how string, db *float64) error {
	if db != nil {
		return s.desk.order(mixer.Order{Do: mixer.Volume, Input: input, DB: *db})
	}
	return s.desk.order(mixer.Order{Do: mixer.Hear, Input: input, How: how})
}

func (d *desk) mix(do string, input int) error {
	how := mixer.Cut
	switch do {
	case "take":
	case "fade":
		how = mixer.Auto
	default:
		return d.order(mixer.Order{Do: do, Input: input})
	}
	if d.chosen().input == input {
		return nil
	}
	if err := d.order(mixer.Order{Do: mixer.Preview, Input: input}); err != nil {
		return err
	}
	return d.order(mixer.Order{Do: how})
}
