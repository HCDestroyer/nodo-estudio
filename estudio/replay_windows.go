package estudio

import (
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"nodo/estudio/motor"
)

// ring is one source kept in memory: it has a drawing and an encoder of its own.
type ring struct {
	src    motor.Source // what it draws, to know when that is another one
	view   *motor.View
	video  motor.Encoder
	audio  motor.Encoder
	out    *motor.Replay
	since  time.Time
	ending time.Time
	secs   int
}

// replays is all there is of the replays. s.mu guards it.
type replays struct {
	rings   map[string]*ring
	closing []*ring
	failed  map[string]time.Time
	clips   []Clip
	busy    string
	play    *replaying
	last    string    // the last file that was written
	paused  time.Time // since when the pilot waits
}

// replaying is what is seen again now.
type replaying struct {
	clip   *Clip
	id     string // of the file while it is open
	back   string // where it goes back to
	speed  int
	from   int // seconds before the end
	asked  time.Time
	at     int64 // where it begins, in milliseconds
	sought time.Time
	on     bool
	ends   time.Time
}

func (s *Studio) replayDir() string {
	return filepath.Join(filepath.Dir(s.opt.Settings), "repeticiones")
}

func (s *Studio) mostReplays() int {
	if s.encoder == "obs_x264" {
		return maxReplaysCPU
	}
	return maxReplays
}

// SetReplay changes what is kept in memory.
func (s *Studio) SetReplay(r Replay) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.check(s.set.moves)
	if len(r.Sources) > s.mostReplays() {
		return ErrFull
	}
	if more := r.memory() - s.set.Replay.memory(); r.On && more > 0 && uint64(more) > freeMemoryMB()/2 {
		return ErrMemory
	}
	s.set.Replay = r
	clear(s.replays.failed)
	s.tendRings(time.Now())
	s.keep()
	return nil
}

// replaySource is what a replay draws, now. s.mu is held.
func (s *Studio) replaySource(id string) motor.Source {
	if id == ReplayProgram {
		return s.fade.Source
	}
	if o := s.open[id]; o != nil {
		return o.scene.Source()
	}
	return 0
}

// tendRings leaves in memory what the settings say. s.mu is held.
func (s *Studio) tendRings(now time.Time) {
	a := &s.replays
	if a.rings == nil {
		a.rings, a.failed = map[string]*ring{}, map[string]time.Time{}
	}
	set := s.set.Replay
	for id, r := range a.rings {
		wanted := set.On && slices.Contains(set.Sources, id) && r.secs == set.Seconds && s.replaySource(id) == r.src
		if !wanted || now.Sub(r.since) > 2*time.Second && !r.out.Active() {
			if wanted {
				log.Printf("the replay of %s stopped: %s", id, r.out.Error())
				a.failed[id] = now
			}
			s.endRing(id, now)
		}
	}
	a.closing = slices.DeleteFunc(a.closing, func(r *ring) bool {
		if r.out.Active() {
			if now.Sub(r.ending) > 3*time.Second {
				s.e.Do(r.out.ForceStop)
			}
			return false
		}
		s.e.Do(r.release)
		return true
	})
	if !set.On {
		return
	}
	for _, id := range set.Sources {
		src := s.replaySource(id)
		if at, bad := a.failed[id]; a.rings[id] != nil || src == 0 || bad && now.Sub(at) < 30*time.Second {
			continue
		}
		var r *ring
		s.e.Do(func() { r = s.newRing(id, src, now) })
		if r == nil {
			a.failed[id] = now
			continue
		}
		delete(a.failed, id)
		a.rings[id] = r
	}
}

// newRing is run on the engine's thread.
func (s *Studio) newRing(id string, src motor.Source, now time.Time) *ring {
	dir := s.replayDir()
	if os.MkdirAll(dir, 0o700) != nil {
		return nil
	}
	set := motor.Settings{"bitrate": replayKbps, "rate_control": "CBR", "keyint_sec": 1, "bf": 0}
	height := s.size().Height
	if s.encoder == "obs_x264" {
		set["preset"], set["bitrate"], height = "ultrafast", replayKbps*2/3, 720
	}
	secs := s.set.Replay.Seconds
	r := &ring{src: src, secs: secs, since: now, view: s.e.NewView(src, height)}
	if r.view == nil {
		return nil
	}
	r.video = motor.NewVideoEncoder(s.encoder, "replay "+id, set)
	r.audio = motor.NewAudioEncoder("replay sound "+id, 64) // the engine does not keep a picture without sound
	r.out = motor.NewReplay("r"+random(5), filepath.ToSlash(dir), secs, secs*replayKbps/8000*3/2)
	if r.video == 0 || r.audio == 0 || r.out == nil {
		r.release()
		return nil
	}
	r.view.Encodes(r.video)
	if !r.out.Start(r.video, r.audio) {
		log.Printf("the replay of %s does not start: %s", id, r.out.Error())
		r.release()
		return nil
	}
	return r
}

func (r *ring) release() {
	if r.out != nil {
		r.out.Release()
	}
	r.video.Release()
	r.audio.Release()
	r.view.Close()
}

func (s *Studio) endRing(id string, now time.Time) {
	a := &s.replays
	r := a.rings[id]
	delete(a.rings, id)
	r.ending = now
	s.e.Do(r.out.Stop)
	a.closing = append(a.closing, r)
}

// makeRoom lets go of the replays: what goes out and what is recorded come first. It says whether there were any.
func (s *Studio) makeRoom() bool {
	a := &s.replays
	if len(a.rings) == 0 && len(a.closing) == 0 {
		return false
	}
	now := time.Now()
	for id := range a.rings {
		a.failed[id] = now.Add(5 * time.Minute)
		s.endRing(id, now)
	}
	for _, r := range a.closing {
		s.e.Do(r.out.ForceStop)
		for end := now.Add(2 * time.Second); r.out.Active() && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		}
		s.e.Do(r.release)
	}
	a.closing = nil
	return true
}

// Again shows what just happened: the last seconds of a source, and then goes back to what was on air.
func (s *Studio) Again(source string, last, speed int) error {
	s.mu.Lock()
	r := s.replays.rings[source]
	if r == nil {
		s.mu.Unlock()
		return ErrNotFound
	}
	if s.replays.busy != "" {
		s.mu.Unlock()
		return ErrBusy
	}
	if s.playsFiles() { // the channel goes on with its own
		s.mu.Unlock()
		return ErrOnAir
	}
	s.replays.busy = source
	was := s.replays.last
	s.e.Do(r.out.Save)
	s.mu.Unlock()
	go s.takeOut(source, r, was, clamp(last, 2, 60), clamp(speed, 20, 100))
	return nil
}

// takeOut waits for the file of a replay and puts it on air.
func (s *Studio) takeOut(source string, r *ring, was string, last, speed int) {
	file := ""
	for end := time.Now().Add(10 * time.Second); file == "" && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		s.mu.Lock()
		if s.replays.rings[source] != r {
			s.replays.busy = ""
			s.mu.Unlock()
			return
		}
		if f := r.out.Saved(); f != "" && f != was {
			file = f
		}
		s.mu.Unlock()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a := &s.replays
	a.busy = ""
	if file == "" {
		log.Printf("the replay of %s was not written", source)
		s.notice = "replay"
		return
	}
	a.last = file
	name := "Programa"
	if t := s.set.take(source); t != nil {
		name = t.Name
	}
	a.clips = append([]Clip{{ID: random(8), Source: source, Name: name, At: time.Now().Unix(), file: file}}, a.clips...)
	for len(a.clips) > maxClips {
		old := a.clips[len(a.clips)-1]
		if a.play != nil && a.play.clip.ID == old.ID {
			break
		}
		a.clips = a.clips[:len(a.clips)-1]
		go func() { _ = os.Remove(old.file) }()
	}
	if !s.playsFiles() {
		s.playClip(a.clips[0], last, speed)
	}
}

// PlayClip shows again one that was seen before.
func (s *Studio) PlayClip(id string, last, speed int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.replays.clips, func(c Clip) bool { return c.ID == id })
	if i < 0 {
		return ErrNotFound
	}
	if s.playsFiles() {
		return ErrOnAir
	}
	s.playClip(s.replays.clips[i], clamp(last, 2, 60), clamp(speed, 20, 100))
	return nil
}

// playsFiles says whether what is on air is a file of the channel or an ad: a replay would leave it halfway.
func (s *Studio) playsFiles() bool {
	return s.set.take(s.set.Program) == nil && (s.replays.play == nil || s.replays.play.id != s.set.Program)
}

func (s *Studio) playClip(c Clip, last, speed int) {
	a := &s.replays
	back := s.set.Program
	if p := a.play; p != nil { // another one on top: it still goes back to the camera
		if p.on || p.id == back {
			back = p.back
		}
		s.dropReplay(p)
	}
	p := &replaying{clip: &c, id: "roll-" + random(8), back: back, speed: speed, from: last, asked: time.Now()}
	a.play = p
	s.e.Do(func() {
		s.openTake(Take{ID: p.id, Name: c.Name, Kind: KindVideo, File: c.file, Volume: 100, slow: speed})
		s.open[p.id].src.Active(true)
	})
}

// StopReplay goes back before its end.
func (s *Studio) StopReplay() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p := s.replays.play; p != nil {
		s.endReplay(p)
	}
}

// followReplay takes what is seen again to the air and brings back what was there. s.mu is held.
func (s *Studio) followReplay(now time.Time) {
	p := s.replays.play
	if p == nil {
		return
	}
	o := s.open[p.id]
	if o == nil {
		s.replays.play = nil
		return
	}
	if p.on {
		if s.set.Program != p.id { // someone took another take: the replay is over
			s.dropReplay(p)
			s.replays.play = nil
			return
		}
		state := 0
		s.e.Do(func() { state = o.src.Media() })
		if !now.Before(p.ends) || now.Sub(p.asked) > time.Second && (state == motor.MediaEnded || state == motor.MediaError) {
			s.endReplay(p)
		}
		return
	}
	if now.Sub(p.asked) > openMost {
		log.Print("the file of a replay does not open")
		s.notice = "replay"
		s.dropReplay(p)
		s.replays.play = nil
		return
	}
	var long, at int64
	s.e.Do(func() {
		if w, _ := o.src.Size(); w == 0 {
			return
		}
		if long = o.src.Length(); long <= 0 {
			return
		}
		if at = o.src.Time(); p.sought.IsZero() { // it is taken to its place while nobody sees it
			p.sought, p.at = now, max(0, long-int64(p.from)*1000)
			o.src.Pause(true)
			if p.at > 0 {
				o.src.Seek(int(p.at) + 500) // it goes to the whole picture before: there is one each second
			}
			long = 0
		}
	})
	if long <= 0 || at < p.at-600 && now.Sub(p.sought) < 2*time.Second {
		return
	}
	if s.set.Program != p.back && s.set.take(s.set.Program) != nil { // it changed while this was prepared
		p.back = s.set.Program
	}
	if s.goTo(p.id, false) != nil {
		return
	}
	s.e.Do(func() { o.src.Pause(false); o.src.Active(false) })
	p.on = true
	seen := time.Duration(long-at) * time.Millisecond * 100 / time.Duration(p.speed)
	p.ends = now.Add(seen - time.Duration(s.set.FadeMs)*time.Millisecond)
}

// endReplay goes back to what was on air.
func (s *Studio) endReplay(p *replaying) {
	if s.set.Program == p.id {
		to := p.back
		if s.open[to] == nil {
			to = "wait"
		}
		_ = s.goTo(to, false)
	}
	s.dropReplay(p)
	s.replays.play = nil
}

// dropReplay closes the file of a replay, a little later: it may still be leaving the air.
func (s *Studio) dropReplay(p *replaying) { s.drop(&playing{Entry: Entry{File: "x"}, id: p.id}) }

// KeepClip copies a replay to the folder of the recordings.
func (s *Studio) KeepClip(id string) (string, error) {
	s.mu.Lock()
	i := slices.IndexFunc(s.replays.clips, func(c Clip) bool { return c.ID == id })
	if i < 0 {
		s.mu.Unlock()
		return "", ErrNotFound
	}
	c, dir, name := s.replays.clips[i], s.folder(), s.set.Name
	s.mu.Unlock()
	to := fileName(dir, name+" repetición "+c.Name, time.Unix(c.At, 0))
	if err := copyFile(c.file, to); err != nil {
		return "", ErrOpen
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.replays.clips {
		if s.replays.clips[i].ID == id {
			s.replays.clips[i].Kept = true
		}
	}
	return to, nil
}

// replayState is what the page shows. s.mu is held.
func (s *Studio) replayState(now time.Time) ReplayState {
	a := &s.replays
	st := ReplayState{Held: map[string]int{}, Failed: []string{}, Busy: a.busy, Clips: append([]Clip{}, a.clips...), Memory: s.set.Replay.memory(), Most: s.mostReplays()}
	for id, r := range a.rings {
		st.Held[id] = min(r.secs, int(now.Sub(r.since).Seconds()))
	}
	for id := range a.failed {
		if slices.Contains(s.set.Replay.Sources, id) {
			st.Failed = append(st.Failed, id)
		}
	}
	slices.Sort(st.Failed)
	if p := a.play; p != nil {
		st.Playing = &PlayingState{Clip: p.clip.ID, Name: p.clip.Name, Speed: p.speed}
		if p.on {
			st.Playing.Ends = p.ends.UnixMilli()
		}
	}
	return st
}

// replayTag is the word that goes over a replay.
func (s *Studio) replayTag() []Graphic {
	if p := s.replays.play; p == nil || !p.on || !s.set.Replay.Tag {
		return nil
	}
	return []Graphic{{ID: "replay", Name: "REPETICIÓN", Kind: GraphicCanvas, Motion: "slide-left", Items: []Item{}, Layers: []Layer{
		{ID: "a", Kind: LayerBox, X: 4, Y: 6, W: 17, H: 6.4, Opacity: 100, Color: "#cf2a2e", Items: []Item{}},
		{ID: "b", Kind: LayerText, X: 4, Y: 6, W: 17, H: 6.4, Opacity: 100, Color: "#ffffff", Text: "REPETICIÓN", Font: "narrow", Bold: true, Align: "center", Size: 4.2, Items: []Item{}},
	}}}
}

// forgetReplays lets go of everything: another panel comes, or the program closes.
func (s *Studio) forgetReplays() {
	r := &s.replays
	s.makeRoom()
	if p := r.play; p != nil {
		s.endReplay(p)
	}
	clear(r.failed)
	for _, c := range r.clips {
		_ = os.Remove(c.file) // the one that is still open stays until the next start
	}
	r.clips = nil
}

// waitsReplay stops the pilot while something is seen again, and gives back that time to what was on air.
func (s *Studio) waitsReplay(now time.Time) bool {
	r := &s.replays
	if r.play != nil {
		if r.paused.IsZero() {
			r.paused = now
		}
		return true
	}
	if !r.paused.IsZero() {
		if n := s.pilot.now; n != nil && !n.ends.IsZero() {
			n.ends = n.ends.Add(now.Sub(r.paused))
		}
		r.paused = time.Time{}
	}
	return false
}

// tidyReplays deletes, when the program starts, those of the last time.
func (s *Studio) tidyReplays() {
	files, _ := filepath.Glob(filepath.Join(s.replayDir(), "*.mp4"))
	for _, f := range files {
		_ = os.Remove(f)
	}
}

type memoryStatus struct {
	length, load                                      uint32
	total, free, page, freePage, virt, freeVirt, more uint64
}

var globalMemory = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")

// freeMemoryMB is how much memory nobody uses.
func freeMemoryMB() uint64 {
	m := memoryStatus{length: uint32(unsafe.Sizeof(memoryStatus{}))}
	if ok, _, _ := globalMemory.Call(uintptr(unsafe.Pointer(&m))); ok == 0 {
		return 1 << 20
	}
	return m.free >> 20
}
