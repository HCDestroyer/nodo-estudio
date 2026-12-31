package estudio

import (
	"context"
	"errors"
	"image"
	"io/fs"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/windows"

	"nodo/estudio/film"
	"nodo/estudio/machine"
	"nodo/estudio/mixer"
	"nodo/estudio/motor"
	"nodo/estudio/uplink"
)

// Options of a studio.
type Options struct {
	Root     string // the engine's folder
	Data     string // settings of the engine
	Settings string // the file with ours
	Phones   string // the address phones dial; empty is every network of this computer
	Version  string // of this program, for the page
	UI       fs.FS  // the page, which also draws the graphics
	Log      func(string)
	Film     film.Command // makes an animation again for the graphics; nil when there is no way
	// USB talks with an ATEM plugged to this computer; nil when there is no way.
	// Startup makes Windows open the program when it starts, or not.
	Startup func(on bool) error
	// Host tells what Windows may do in the middle of a program; nil when it is not looked at.
	Host func() machine.Host
	USB  func(ctx context.Context, orders <-chan mixer.Order, tell func(mixer.State)) error
}

// one is a take that is open.
type one struct {
	item   motor.Item   // where its picture goes in the scene
	how    int          // the way it is drawn
	src    motor.Source // its own picture; 0 in a mix
	extra  []motor.Source
	scene  motor.Scene
	parts  mixed // of a mix, or that picture in its place
	meter  *motor.Meter
	flow   flow   // the sound of a camera
	seen   bool   // it has had a picture
	size   [2]int // of that picture
	lostAt time.Time
	// Of a signal of the network: where it was, when it moved, and when it was opened again.
	at      int64
	movedAt time.Time
	again   time.Time
	deaf    bool // a window whose sound is being taken again
	// Its sound: out of the program, in the headphones, without any, and where it goes now.
	quiet, listen, dumb bool
	once                bool // a video that starts when it goes on air: it is not woken before
	way                 way
}

type channel struct {
	src   motor.Source
	meter *motor.Meter
	at    int // of the program

	quiet, listen bool
	way           way
}

// Studio is the open studio.
type Studio struct {
	opt Options
	e   *motor.Engine

	video  motor.Video
	photos photos

	mu        sync.Mutex // before the engine's thread, never after
	set       Settings
	open      map[string]*one
	stage     stage
	frame     framing
	using     using // the page someone is using
	again     bool
	mics      map[string]*channel
	fade      motor.Transition
	layer     layer
	draft     drafts // what the window sees drawn
	making    making // an animation for the graphics
	pace      pace
	lostNets  []string // addresses of no use
	cut       Doing    // what the last run left without ending
	beats     atomic.Uint64
	pilot     pilot
	deskPilot deskPilot
	replays   replays
	panels    map[string]*Panel // those that are not open
	lostPanel bool              // one could not be read
	closing   bool
	stuck     bool                 // the engine could not be closed
	noWeb     bool                 // the part that draws web pages did not start: no graphics
	shown     map[string]time.Time // when each graphic was turned on
	aired     time.Time            // when the take on air got there
	cues      follow               // the graphics that came with a camera or a scene
	air       *air
	nodo      *nodo
	desk      *desk
	rec       *recording
	leaving   sync.WaitGroup // outputs that are being closed
	encoder   string
	monitors  map[string]*motor.Monitor
	saveErr   error
	earsHeld  bool        // nothing is heard: it would go out twice
	earsLater bool        // a change of what is heard is not finished
	easy      atomic.Bool // the page has to cost as little as it can
	copied    time.Time   // when the last copy of the settings was made
	notice    string      // something the person should know, by code

	warm      *road // to the server, before the air
	roadAt    time.Time
	nets      []uplink.Path
	diary     diary
	review    Review
	fixedNets []uplink.Path // the connections of a test
	level     levels
	reel      reel
	pressed   map[string]bool // buttons that are still doing their things
	sheet     atomic.Pointer[image.RGBA]
	small     small
	counts    counts
	stop      chan struct{}
	ended     sync.WaitGroup
}

// Channels of the program: the picture, what goes over it, and then the microphones.
const (
	chProgram  = 0
	chWebs     = 1
	chGraphics = 2
	chMics     = 8
	maxMics    = 16
)

// Open starts the engine and opens every take.
func Open(opt Options) (*Studio, error) {
	set, damage := Load(opt.Settings)
	if damage != nil {
		log.Printf("settings: %v", damage)
		putAside(opt.Settings)
	}
	h := set.Output.Height
	e, err := motor.Open(motor.Config{Root: opt.Root, Config: opt.Data, Log: opt.Log, Video: motor.Video{Width: h * 16 / 9, Height: h, FPS: set.Output.FPS}})
	if err != nil {
		return nil, err
	}
	s := &Studio{opt: opt, e: e, video: motor.Video{Width: h * 16 / 9, Height: h, FPS: set.Output.FPS}, set: set, open: map[string]*one{}, mics: map[string]*channel{}, monitors: map[string]*motor.Monitor{}, shown: map[string]time.Time{}, stop: make(chan struct{})}
	s.draft.pics = make(chan Drawn, 1)
	s.making.turn = make(chan struct{}, 1)
	s.photos.dir = filepath.Join(filepath.Dir(opt.Settings), "fotos")
	go s.photos.tidy()
	s.nodo = newNodo(set.Nodo, s.nodoTook)
	s.desk = newDesk(opt.USB)
	s.desk.moved = func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		select {
		case <-s.stop:
		default:
			s.tendCues()
		}
	}
	s.useDesk()
	s.encoder = pickEncoder(e.Encoders())
	s.mu.Lock()
	defer s.mu.Unlock()
	s.small.rate = sheetsEach
	s.small.asked.Store(time.Now().UnixMilli())
	switch {
	case errors.Is(damage, errOld):
		s.notice = "settings"
		s.keep()
	case damage != nil:
		s.notice = "settings lost"
	default:
		s.keepCopy(time.Now())
		if _, err := os.Stat(opt.Settings); errors.Is(err, os.ErrNotExist) {
			s.keep() // a copy with no file would look like a loss the next time
		}
	}
	s.loadPanels()
	s.lostPanel = s.lostPanel || damage != nil // what the damaged file used is not to be deleted
	s.listenLayer()
	e.Do(func() {
		s.fade = motor.NewFade(s.size())
		if d := s.set.Ears; d.Device != "" {
			motor.SetEars(motor.Device{ID: d.Device, Name: d.Name})
		}
		s.openStage()
		s.openAll()
		if o := s.open[s.set.Program]; o != nil {
			s.fade.Cut(o.scene.Source())
		}
		s.cells()
		e.Sheet(sheetsEach, func(m *image.RGBA) { s.sheet.Store(m) })
	})
	s.tidyReplays()
	s.openLayer()
	ways, lost := networks(set.Output)
	s.lostNets = lost
	s.useNetworks(ways)
	if s.cut = set.Doing; !s.cut.any() {
		s.cut = Doing{}
	}
	if set.Auto.On {
		_ = s.startPilot(PilotChannel)
	}
	s.reel.soon = make(chan struct{}, 1)
	s.ended.Add(6)
	go s.followReel()
	go s.fly()
	go func() { defer s.ended.Done(); s.desk.run(s.stop) }()
	go func() { defer s.ended.Done(); s.nodo.run(s.stop) }()
	go s.watch()
	go s.listen()
	return s, nil
}

// openAll opens the takes and the sound of the settings that are not open. On the engine's thread.
func (s *Studio) openAll() {
	for _, mixes := range []bool{false, true} { // the mixes use the others
		for _, t := range s.set.Takes {
			if (t.Kind == KindMix) == mixes && s.open[t.ID] == nil {
				s.openTake(t)
			}
		}
	}
	for _, m := range s.set.Mics {
		s.openMic(m)
	}
}

// size of the picture. It is the one the engine started with: the settings may ask for another for the next start.
func (s *Studio) size() motor.Video { return s.video }

// Close ends the air, the recording and the engine. The program is to end next: an output that still waits for a server that
// does not answer is left as it is, engine included.
func (s *Studio) Close() {
	close(s.stop)
	s.ended.Wait()
	s.StopAir()
	s.StopRecording()
	left := make(chan struct{})
	go func() { s.leaving.Wait(); close(left) }()
	select {
	case <-left:
	case <-time.After(5 * time.Second):
		log.Print("closing with a server that does not answer")
		s.stuck = true
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.warm != nil {
		s.warm.close()
		s.warm = nil
	}
	s.forgetReplays()
	s.endDraft()
	s.e.Do(func() {
		for k, m := range s.monitors {
			m.Close()
			delete(s.monitors, k)
		}
		s.e.SetCells(nil)
		for ch := range chMics + maxMics {
			motor.SetChannel(ch, 0)
		}
		s.closeStage()
		s.fade.Release()
		s.closeLayer()
		for id := range s.open {
			if t := s.set.take(id); t != nil && t.Kind == KindMix {
				s.closeTake(id)
			}
		}
		for id := range s.open {
			s.closeTake(id)
		}
		for id := range s.mics {
			s.closeMic(id)
		}
	})
	s.counts.meter.Close()
	s.e.Close()
}

// End finishes the program after Close. With the engine still open, its parts would fail while Windows takes them out one by
// one: it ends at once, with everything already saved.
func (s *Studio) End() {
	if s.stuck {
		_ = windows.TerminateProcess(windows.CurrentProcess(), 0)
	}
}

// keep saves the settings. s.mu is held.
func (s *Studio) keep() {
	if s.saveErr = save(s.opt.Settings, s.set); s.saveErr != nil {
		log.Printf("saving: %v", s.saveErr)
		return
	}
	if now := time.Now(); now.Sub(s.copied) > copyEach {
		s.keepCopy(now)
	}
}

func (s *Studio) keepCopy(now time.Time) {
	s.copied = now
	if err := saveCopy(s.opt.Settings, s.set); err != nil {
		log.Printf("copy of the settings: %v", err)
	}
}

// cells tells the engine the order of the small pictures. On the engine's thread.
func (s *Studio) cells() {
	var c []motor.Source
	for _, t := range s.set.Takes {
		if o := s.open[t.ID]; o != nil {
			c = append(c, o.scene.Source())
		} else {
			c = append(c, 0)
		}
	}
	if o := s.open[s.set.Program]; o != nil && s.set.take(s.set.Program) == nil { // a file of the channel, the last one
		c = append(c, o.scene.Source())
	}
	s.e.SetCells(c)
}

// Prepare puts a take in the preview.
func (s *Studio) Prepare(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.set.take(id) == nil {
		return ErrNotFound
	}
	s.set.Preview = id
	s.show()
	s.tendCues()
	s.keep()
	return nil
}

// Go takes a take to the program, with a cut or a crossfade. With no id, the one in the preview; the preview gets the one
// that was on air.
func (s *Studio) Go(id string, cut bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" {
		id = s.set.Preview
	}
	if s.open[id] == nil {
		return ErrNotFound
	}
	s.byHand(id)
	return s.goTo(id, cut)
}

func (s *Studio) goTo(id string, cut bool) error {
	o := s.open[id]
	if o == nil {
		return ErrNotFound
	}
	if id == s.set.Program {
		return nil
	}
	if s.set.Preview == id && s.set.take(s.set.Program) != nil {
		s.set.Preview = s.set.Program
	}
	files := s.set.take(id) == nil || s.set.take(s.set.Program) == nil
	s.set.Program, s.aired = id, time.Now()
	s.e.Do(func() {
		if cut || !s.fade.Fade(o.scene.Source(), s.set.FadeMs) {
			s.fade.Cut(o.scene.Source())
		}
		if files {
			s.cells()
		}
		s.route()
	})
	s.show()
	s.tendCues()
	s.keep()
	return nil
}

// SetSpace arranges the screen; with no columns, as it came.
func (s *Studio) SetSpace(p Space) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.repair()
	s.set.Space = p
	s.keep()
}

// AskClose tells the page to ask whether to close, or that it was answered.
func (s *Studio) AskClose(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closing = on
}

// Over sets the crossfade's length and the name of the program.
func (s *Studio) Over(fadeMs *int, name *string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fadeMs != nil {
		s.set.FadeMs = min(max(*fadeMs, 100), 3000)
	}
	if name != nil && *name != "" && len(*name) <= 80 {
		s.set.Name = *name
	}
	s.keep()
}

// Order changes the order of the takes.
func (s *Studio) Order(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(ids) != len(s.set.Takes) {
		return ErrInvalid
	}
	var next []Take
	for _, id := range ids {
		t := s.set.take(id)
		if t == nil || slices.ContainsFunc(next, func(x Take) bool { return x.ID == id }) {
			return ErrInvalid
		}
		next = append(next, *t)
	}
	s.set.Takes = next
	s.e.Do(s.cells)
	s.keep()
	return nil
}

// SetGroups and Gather change the groups of the scenes, and which ones have each scene.
func (s *Studio) SetGroups(in []GroupChange) error {
	return s.grouped(func(n *Settings) error { return n.changeGroups(in) })
}

func (s *Studio) Gather(ids []string, name string) error {
	return s.grouped(func(n *Settings) error { return n.gather(ids, name) })
}

func (s *Studio) grouped(f func(*Settings) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.set
	if err := f(&next); err != nil {
		return err
	}
	s.set.Takes, s.set.Groups = next.Takes, next.Groups
	s.keep()
	return nil
}

// Monitor opens the monitor «preview» or «program» in a window of this program. Not from that window's thread.
func (s *Studio) Monitor(name string, hwnd uintptr, w, h int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.monitors[name] != nil {
		return
	}
	s.e.Do(func() {
		if m := s.e.NewMonitor(hwnd, w, h); m != nil {
			s.monitors[name] = m
		}
	})
	s.show()
}

// SizeMonitor follows the window of a monitor. A hidden one is not drawn.
func (s *Studio) SizeMonitor(name string, w, h int, on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m := s.monitors[name]; m != nil {
		s.e.Do(func() {
			if on {
				m.Resize(w, h)
			}
			m.Enable(on)
		})
	}
}

// CloseMonitor ends a monitor: its window goes away.
func (s *Studio) CloseMonitor(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m := s.monitors[name]; m != nil {
		delete(s.monitors, name)
		s.e.Do(m.Close)
	}
}

// show tells the preview monitor what to show. s.mu is held.
func (s *Studio) show() {
	if m := s.monitors["preview"]; m != nil {
		if o := s.open[s.set.Preview]; o != nil {
			m.Show(o.scene.Source())
		}
	}
}

// watch looks after the studio: the air and the recording four times a second; the graphics, the cameras that go away and the
// connections, once.
func (s *Studio) watch() {
	defer s.ended.Done()
	t := time.NewTicker(250 * time.Millisecond)
	defer t.Stop()
	for i := 0; ; i++ {
		var now time.Time
		select {
		case <-s.stop:
			return
		case now = <-t.C:
		}
		var nets []uplink.Path
		var lost []string
		if i%16 == 0 { // it may take a while: not with the studio waiting
			s.mu.Lock()
			o := s.set.Output
			o.Off, o.More = slices.Clone(o.Off), slices.Clone(o.More)
			s.mu.Unlock()
			nets, lost = networks(o)
		}
		s.mu.Lock()
		s.diary.awake(now)
		s.endUse(false)
		h := s.e.Health()
		s.pace.look(now, h.Frames, h.Lagged)
		s.tendCues()
		if i%4 == 0 {
			s.e.Do(func() {
				s.look(now)
			})
			s.rescue(now)
			s.tendGraphics(now)
			s.tendEars()
		} else if s.earsLater {
			s.e.Do(s.route)
		}
		if nets != nil {
			s.lostNets = lost
			s.useNetworks(nets)
		}
		s.follow(now)
		if i%4 == 0 {
			s.tendSheet(now)
			s.tendRings(now)
		}
		s.mu.Unlock()
		s.beats.Add(1)
	}
}

// look sees which takes have a picture. On the engine's thread.
func (s *Studio) look(now time.Time) {
	for id, o := range s.open {
		if o.src == 0 {
			continue
		}
		w, h := o.src.Size()
		t := s.set.take(id)
		if t != nil && t.Kind == KindStream && w > 0 && o.still(now) {
			w = 0
		}
		if w > 0 {
			// When a program is opened again its sound is still that of the old one: it is let go and, at the next look, taken
			// again, because the engine puts together the changes that come at once.
			if t != nil && t.Kind == KindWindow && t.Sound && (o.deaf || !o.lostAt.IsZero()) {
				o.deaf = !o.deaf
				x := *t
				x.Sound = !o.deaf
				_, set := s.input(x)
				o.src.Update(set)
			}
			o.seen, o.lostAt, o.size = true, time.Time{}, [2]int{w, h}
			s.sharpen(o)
			s.tendSound(o, t, now)
		} else if o.seen && o.lostAt.IsZero() {
			o.lostAt = now
		}
	}
}

const (
	stillFor   = 3 * time.Second
	reopenEach = 8 * time.Second
)

// still says whether a signal stopped coming. Some, like UDP, just go quiet: the last picture would stay on air. It is
// opened again now and then, because a few never come back by themselves.
func (o *one) still(now time.Time) bool {
	if at := o.src.Time(); at != o.at || o.movedAt.IsZero() {
		o.at, o.movedAt = at, now
		return false
	}
	if now.Sub(o.movedAt) < stillFor {
		return false
	}
	if now.Sub(o.again) > reopenEach {
		o.again = now
		o.src.Restart()
	}
	return true
}

// rescue goes to the waiting screen when what is on air loses its picture.
func (s *Studio) rescue(now time.Time) {
	o := s.open[s.set.Program]
	if !s.set.Output.EmergencyCut || s.air == nil || o == nil || o.lostAt.IsZero() || now.Sub(o.lostAt) < time.Second {
		return
	}
	s.notice = "lost:" + s.set.Program
	_ = s.goTo("wait", true)
}

// gain turns the 0 to 100 of a fader into a multiplier: the ear hears the cube of it as even steps.
func gain(v int) float32 { f := float32(v) / 100; return f * f * f }

// decibels of a fader.
func decibels(v int) float64 {
	if v <= 0 {
		return -100
	}
	return 60 * math.Log10(float64(v)/100)
}
