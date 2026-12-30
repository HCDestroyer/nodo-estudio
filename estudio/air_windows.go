package estudio

import (
	"context"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"nodo/estudio/motor"
	"nodo/estudio/uplink"
)

const audioKbps = 160

// air is the program going out. Opening and closing an output waits for the network, seconds at times, so it is never done
// on the engine's thread nor with the studio locked: the takes have to keep changing with a dead server.
type air struct {
	to      target
	out     *motor.Output
	video   motor.Encoder
	audio   motor.Encoder
	busy    atomic.Bool // it is being opened
	refused atomic.Bool // the engine could not even begin
	road    *road       // of srtla
	courier *courier    // of SRT
	began   bool        // the engine has started to give
	since   time.Time
	ending  time.Time // when it was asked to end
	tried   time.Time
	broken  time.Time // since when it does not get there
	why     string    // and why, by code
	kbps    int
	care    care
	lastB   uint64
	lastAt  time.Time
	mbps    float64
	sent    int // pictures, or packets when it goes by SRT
	dropped int
}

// road is the sender that uses every connection at once.
type road struct {
	server string
	s      *uplink.Sender
	cancel context.CancelFunc
	done   chan struct{}
}

func openRoad(t target) (*road, error) {
	s, err := uplink.Listen(uplink.Config{Server: t.server, Listen: "127.0.0.1:0", Latency: time.Duration(t.latency) * time.Millisecond})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &road{server: t.server, s: s, cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(r.done)
		if err := s.Run(ctx); err != nil && ctx.Err() == nil {
			log.Printf("connections: %v", err)
		}
	}()
	return r, nil
}

func (r *road) close() { r.cancel(); <-r.done }

// networks of this computer that can be used, with whether the person wants them.
func networks(o Output) (ways []uplink.Path, lost []string) {
	all, err := uplink.Interfaces()
	if err != nil {
		return nil, nil
	}
	var server net.IP
	if t, err := parseAddress(o.Address); err == nil && t.kind == "srtla" {
		host, _, _ := net.SplitHostPort(t.server)
		server = net.ParseIP(host)
	}
	out := []uplink.Path{}
	for _, i := range all {
		if near, ok := i.To(server); ok {
			out = append(out, near.Path(o.use(i.ID)))
			continue
		}
		if i.Virtual || !i.Gateway && i.Kind != uplink.KindMobile {
			continue
		}
		lost = append(lost, i.Lost()...)
		out = append(out, i.Path(o.use(i.ID)))
		for _, x := range i.Others() {
			p := x.Path(uplink.UseOff) // they may share the way: only those that are asked for
			if slices.Contains(o.More, x.ID) {
				p.Use = uplink.UseNormal
			}
			out = append(out, p)
		}
	}
	return out, lost
}

// use says whether a connection is wanted.
func (o *Output) use(id string) string {
	if slices.Contains(o.Off, id) {
		return uplink.UseOff
	}
	return uplink.UseNormal
}

// useNetworks takes the networks there are now: a phone may have been plugged in. s.mu is held.
func (s *Studio) useNetworks(n []uplink.Path) {
	if s.fixedNets != nil {
		n = s.fixedNets
	}
	s.nets = n
	s.diary.networks(n)
	if s.warm != nil {
		if time.Since(s.roadAt) > 5*time.Minute { // the check was left halfway
			go s.warm.close()
			s.warm = nil
		} else {
			s.warm.s.SetPaths(n)
		}
	}
	if s.air != nil && s.air.road != nil {
		s.air.road.s.SetPaths(n)
	}
}

// takeRoad gives the sender the check opened, or a new one.
func (s *Studio) takeRoad(t target) (*road, error) {
	if r := s.warm; r != nil {
		s.warm = nil
		if r.server == t.server {
			return r, nil
		}
		go r.close()
	}
	r, err := openRoad(t)
	if err == nil {
		r.s.SetPaths(s.nets)
	}
	return r, err
}

// pickEncoder chooses the graphics card's encoder, or the processor's when there is none.
// NODO_PROCESADOR=1 leaves the card alone: for a card whose own encoder fails.
func pickEncoder(have []string) string {
	if os.Getenv("NODO_PROCESADOR") == "1" {
		return "obs_x264"
	}
	for _, id := range []string{"obs_nvenc_h264_tex", "h264_texture_amf", "obs_qsv11_v2", "obs_x264"} {
		if slices.Contains(have, id) {
			return id
		}
	}
	return "obs_x264"
}

// preset of the encoder of the processor.
func (s *Studio) preset() string {
	if s.set.Output.Light {
		return "superfast"
	}
	return "veryfast"
}

func (s *Studio) airSettings(kbps int) motor.Settings {
	set := motor.Settings{"bitrate": kbps, "rate_control": "CBR", "keyint_sec": 2, "bf": 0, "repeat_headers": true}
	if s.encoder == "obs_x264" {
		set["preset"], set["tune"] = s.preset(), "zerolatency"
	}
	return set
}

// StartAir begins to send the program to the address of the settings.
func (s *Studio) StartAir() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cut = Doing{}
	return s.startAir()
}

func (s *Studio) startAir() error {
	if s.air != nil {
		return ErrBusy
	}
	t, err := parseAddress(s.set.Output.Address)
	if err != nil {
		return err
	}
	a := &air{to: t, kbps: s.set.Output.Kbps, since: time.Now(), lastAt: time.Now()}
	kind, server := "rtmp_output", t.url
	switch t.kind {
	case "rtmp":
	case "hls":
		kind = "ffmpeg_hls_muxer"
	case "udp", "rtp":
		if a.courier, err = newWire(t); err != nil {
			return ErrOpen
		}
		kind, server = "ffmpeg_mpegts_muxer", a.courier.addr()
	default:
		to := t.server
		if t.kind == "srtla" {
			if a.road, err = s.takeRoad(t); err != nil {
				return ErrOpen
			}
			to = a.road.s.Addr()
		}
		var ready func() bool
		if r := a.road; r != nil {
			ready = func() bool { return r.s.Status().Connected }
		}
		if a.courier, err = newCourier(to, t, ready); err != nil {
			if a.road != nil {
				go a.road.close()
			}
			return ErrOpen
		}
		kind, server = "ffmpeg_mpegts_muxer", a.courier.addr()
	}
	s.e.Do(func() {
		a.video = motor.NewVideoEncoder(s.encoder, "air", s.airSettings(a.kbps))
		a.audio = motor.NewAudioEncoder("air sound", audioKbps)
		a.out = motor.NewOutput(kind, "air", nil, server, t.key)
	})
	s.air, s.notice = a, ""
	if a.out == nil || a.video == 0 || a.audio == 0 {
		s.finishAir()
		return ErrOpen
	}
	a.out.SetReconnect(0, 1) // this program tries again by itself, for as long as it takes
	a.open(a.since)
	log.Printf("on air by %s, at %d kbit/s", t.kind, a.kbps) // not to where: people send this file
	s.nodo.onAir()
	s.doing(func(d *Doing) { d.Air = true })
	if s.set.Output.RecordOnAir && s.rec == nil {
		if err := s.startRecording(); err != nil {
			s.notice = "recording"
		}
	}
	return nil
}

// open tries to reach the server.
func (a *air) open(now time.Time) {
	a.tried = now
	a.busy.Store(true)
	go func() {
		defer a.busy.Store(false)
		if !a.out.Start(a.video, a.audio) {
			a.refused.Store(true)
		}
	}()
}

// StopAir ends the air and waits until it is out.
func (s *Studio) StopAir() {
	s.mu.Lock()
	on := s.air != nil && s.air.ending.IsZero()
	s.mu.Unlock()
	if on {
		s.nodo.offAir()
	}
	s.mu.Lock()
	if a := s.air; a != nil && a.ending.IsZero() {
		a.ending = time.Now()
		if a.out.Active() { // to one that is still calling the server it would wait for the answer
			a.out.Stop()
		}
	}
	s.mu.Unlock()
	s.wait(func() bool { return s.air == nil })
}

// wait looks after the outputs that are ending until done says so.
func (s *Studio) wait(done func() bool) {
	for {
		s.mu.Lock()
		s.follow(time.Now())
		ok := done()
		s.mu.Unlock()
		if ok {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// finishAir lets go of the air; closing it goes on by itself.
func (s *Studio) finishAir() {
	a := s.air
	s.air = nil
	s.diary.air(nil)
	log.Printf("the air ended after %v", time.Since(a.since).Round(time.Second))
	s.doing(func(d *Doing) { d.Air = false })
	s.leaving.Add(1)
	go func() {
		defer s.leaving.Done()
		if a.out != nil {
			for t := time.Now(); (a.busy.Load() || !a.out.Active() && a.out.Trying()) && time.Since(t) < time.Minute; {
				time.Sleep(20 * time.Millisecond)
			}
			if a.out.Active() {
				a.out.ForceStop()
			}
			a.out.Release()
		}
		a.video.Release()
		a.audio.Release()
		if a.courier != nil {
			a.courier.close()
		}
		if a.road != nil {
			a.road.close()
		}
	}()
}

const (
	giveTime = 4 * time.Second // to an output that is asked to end
	tryEvery = 2 * time.Second
	// slowStart is what a loaded computer may need to begin: until then nothing has fallen.
	slowStart = 5 * time.Second
)

// follow looks after the air and the recording: it ends what was asked to end, opens again what fell and keeps the quality
// within what the connections give. s.mu is held.
func (s *Studio) follow(now time.Time) {
	if r := s.rec; r != nil {
		s.followRecording(r, now)
	}
	a := s.air
	if a == nil {
		return
	}
	active := a.out.Active()
	if !a.ending.IsZero() {
		if !active || now.Sub(a.ending) > giveTime {
			s.finishAir()
		}
		return
	}
	if a.refused.Swap(false) && s.makeRoom() { // the graphics card can compress only so many pictures at once
		a.tried = time.Time{}
	}
	if !active {
		if now.Sub(a.since) < time.Second {
			return
		}
		// With the courier the engine only has to begin; without it, it is the server that does not answer.
		if a.began || a.courier == nil || now.Sub(a.since) > slowStart {
			a.fell(now, "cut")
		}
		if now.Sub(a.tried) >= tryEvery && !a.busy.Load() && !a.out.Trying() { // two attempts at once would break each other
			a.open(now)
		}
		return
	}
	a.began = true
	if now.Sub(a.lastAt) >= time.Second {
		a.measure(now)
		if a.road != nil {
			s.diary.air(a.road.s.Status().Links)
		}
	}
	if a.road != nil && s.set.Output.AutoQuality {
		s.tune(a, now)
	}
}

// fell notes that the program is not getting there.
func (a *air) fell(now time.Time, why string) {
	if a.broken.IsZero() {
		log.Printf("the air fell: %s", why)
		a.broken = now
	}
	a.why, a.mbps = why, 0
}

// packet is what fits in one of those that go by SRT, in bytes.
const packet = 1316

// measure sees, once a second, how much is getting there.
func (a *air) measure(now time.Time) {
	b, sent, dropped := a.out.Bytes(), a.out.Frames(), a.out.Dropped()
	if k := a.courier; k != nil {
		b, dropped = k.sent.Load(), int(k.lost.Load())
		sent = int(b / packet)
		if !k.up.Load() {
			if why := k.why.Load().(string); why != "" || now.Sub(a.since) > slowStart {
				a.fell(now, why)
			}
			a.lastB, a.lastAt = b, now
			return
		}
	}
	if r := a.road; r != nil { // the engine only sees the way to this sender, that loses nothing
		u := r.s.Status()
		sent, dropped = int(u.Bytes/packet), int(u.Late)
	}
	switch {
	case b > a.lastB:
		if !a.broken.IsZero() {
			log.Printf("the air is back after %v", now.Sub(a.broken).Round(time.Second))
		}
		a.broken, a.why = time.Time{}, ""
		a.mbps = float64(b-a.lastB) * 8 / now.Sub(a.lastAt).Seconds() / 1e6
	case now.Sub(a.since) > slowStart:
		a.fell(now, "cut")
	}
	a.lastB, a.lastAt, a.sent, a.dropped = b, now, sent, dropped
}

// tune changes the bitrate to what the connections give.
func (s *Studio) tune(a *air, now time.Time) {
	u := a.road.s.Status()
	if !u.Source {
		return
	}
	live := 0
	for _, l := range u.Links {
		if l.State == uplink.StateLive || l.State == uplink.StateIdle {
			live++
		}
	}
	a.care.with(live, now)
	to := a.care.next(now, a.kbps, s.set.Output.Kbps, audioKbps, u.WaitMs, min(250, float64(a.to.latency)/5), u.Late, u.TakenMbps*1000)
	if to != a.kbps {
		log.Printf("quality: %d to %d kbit/s", a.kbps, to)
		a.kbps = to
		a.video.Update(s.airSettings(to))
	}
}

// recording is the program going to a file.
type recording struct {
	out          *motor.Output
	video, audio motor.Encoder
	file         string
	since        time.Time
	ending       time.Time
}

// StartRecording records the program.
func (s *Studio) StartRecording() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rec != nil {
		return ErrBusy
	}
	return s.startRecording()
}

// Folder is where the recordings go.
func (s *Studio) folder() string {
	if f := s.set.Output.Folder; f != "" {
		return f
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Videos", "Nodo Estudio")
}

func (s *Studio) startRecording() error {
	dir := s.folder()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ErrOpen
	}
	r := &recording{since: time.Now(), file: fileName(dir, s.set.Name, time.Now())}
	ok := false
	begin := func() {
		// It has its own encoder, so that a bad connection does not spoil the file.
		set := motor.Settings{"rate_control": "VBR", "bitrate": s.recordKbps(), "max_bitrate": s.recordKbps() * 3 / 2, "keyint_sec": 2}
		if s.encoder == "obs_x264" {
			set["preset"] = s.preset()
		}
		r.video = motor.NewVideoEncoder(s.encoder, "recording", set)
		r.audio = motor.NewAudioEncoder("recording sound", 192)
		r.out = motor.NewOutput("mp4_output", "recording", motor.Settings{"path": filepath.ToSlash(r.file)}, "", "")
		ok = r.out != nil && r.video != 0 && r.out.Start(r.video, r.audio)
	}
	s.e.Do(begin)
	s.rec = r
	if !ok && s.finishRecording() && s.makeRoom() { // the graphics card can compress only so many pictures at once
		s.e.Do(begin)
		s.rec = r
		if !ok {
			s.finishRecording()
		}
	}
	if !ok {
		return ErrOpen
	}
	s.doing(func(d *Doing) { d.Record = true })
	return nil
}

func (s *Studio) recordKbps() int {
	k := 12000
	if s.video.Height == 720 {
		k = 7000
	}
	if s.video.FPS == 60 {
		k = k * 3 / 2
	}
	return k
}

// fileName of a new recording: the program's name and the time, with nothing Windows refuses.
func fileName(dir, name string, now time.Time) string {
	clean := strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return ' '
		}
		return r
	}, name))
	if clean == "" {
		clean = "Programa"
	}
	base := filepath.Join(dir, clean+" "+now.Format("2006-01-02 15.04.05"))
	file := base + ".mp4"
	for i := 2; ; i++ {
		if _, err := os.Stat(file); os.IsNotExist(err) {
			return file
		}
		file = base + " (" + strconv.Itoa(i) + ").mp4"
	}
}

// StopRecording ends the file and waits until it is whole.
func (s *Studio) StopRecording() string {
	s.mu.Lock()
	r := s.rec
	if r != nil && r.ending.IsZero() {
		r.ending = time.Now()
		s.e.Do(r.out.Stop)
	}
	s.mu.Unlock()
	if r == nil {
		return ""
	}
	s.wait(func() bool { return s.rec != r })
	return r.file
}

func (s *Studio) followRecording(r *recording, now time.Time) {
	if r.out.Active() {
		if !r.ending.IsZero() && now.Sub(r.ending) > 15*time.Second {
			s.e.Do(r.out.ForceStop)
		}
		return
	}
	if r.ending.IsZero() { // the disk is full, or the folder is gone
		log.Printf("the recording ended: %s", r.out.Error())
		s.notice = "recording"
	}
	s.finishRecording()
}

func (s *Studio) finishRecording() bool {
	r := s.rec
	s.rec = nil
	s.doing(func(d *Doing) { d.Record = false })
	s.e.Do(func() {
		if r.out != nil {
			r.out.Release()
		}
		r.video.Release()
		r.audio.Release()
	})
	return true
}

// dial tells whether something answers at an address of TCP.
func dial(server string) error {
	c, err := net.DialTimeout("tcp", server, 4*time.Second)
	if err == nil {
		c.Close()
	}
	return err
}
