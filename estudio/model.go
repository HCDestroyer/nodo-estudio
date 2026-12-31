// Package estudio is the studio itself: takes, sound, what goes over the picture, the air and the recording.
package estudio

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Kinds of take.
const (
	KindCamera = "camera" // a camera, a capture card or a mixer that Windows sees as a camera
	KindPhone  = "phone"  // a phone that sends by SRT to this computer
	KindScreen = "screen"
	KindWindow = "window"
	KindImage  = "image"
	KindVideo  = "video"
	KindSaver  = "saver"  // a moving background
	KindStream = "stream" // a signal of the network
	KindWeb    = "web"    // a web page
	KindMix    = "mix"    // several takes in one picture
	KindWait   = "wait"   // the waiting screen
)

// Layouts of a mix, with how many takes each one holds.
var Layouts = map[string]int{"side": 2, "corner": 2, "three": 3, "four": 4}

// MaxTakes is how many small pictures fit in the sheet.
const MaxTakes = 32

// Take is something that can go on air with one click.
type Take struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Kind   string   `json:"kind"`
	Group  string   `json:"group,omitempty"`  // where it is kept in the page
	Device string   `json:"device,omitempty"` // camera, screen or window
	Audio  string   `json:"audio,omitempty"`  // camera: the device that has its sound
	File   string   `json:"file,omitempty"`
	URL    string   `json:"url,omitempty"`  // web page or signal of the network
	Zoom   int      `json:"zoom,omitempty"` // web page: percent, 0 is as it comes
	Port   int      `json:"port,omitempty"` // phone
	Key    string   `json:"key,omitempty"`  // phone
	Layout string   `json:"layout,omitempty"`
	Parts  []string `json:"parts,omitempty"`
	Places []Place  `json:"places,omitempty"` // of each part of a mix; of the others, only if they were moved or cut
	Back   string   `json:"back,omitempty"`   // the colour behind them
	Blend  float64  `json:"blend,omitempty"`  // how wide the place is where those that touch go one into the other, in parts of a hundred
	Loop   bool     `json:"loop,omitempty"`
	// Title and Subtitle are what the lower third that follows the takes says while this one is on air.
	Title    string `json:"title,omitempty"`
	Subtitle string `json:"subtitle,omitempty"`
	// Sound says that the take's own sound is used, only while it is on air.
	Sound  bool `json:"sound"`
	Listen bool `json:"listen,omitempty"` // in the headphones, on air or not
	Volume int  `json:"volume"`           // 0 to 100; 100 is as it comes
	Muted  bool `json:"muted"`
	Cues
	// Mixer is the ATEM that sends this camera, to control it.
	Mixer *Mixer `json:"mixer,omitempty"`
	Saver *Saver `json:"saver,omitempty"`
	slow  int    // a file seen at another speed: percent
}

// Mic is a sound device that is always open.
type Mic struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Device  string `json:"device"`
	System  bool   `json:"system,omitempty"` // what this computer plays, in place of a microphone
	Volume  int    `json:"volume"`
	Muted   bool   `json:"muted"`
	DelayMs int    `json:"delayMs"`
	Listen  bool   `json:"listen,omitempty"` // in the headphones
}

// Output is where the program goes and how.
type Output struct {
	Address      string   `json:"address"`
	Kbps         int      `json:"kbps"`
	Height       int      `json:"height"`
	FPS          int      `json:"fps"`
	RecordOnAir  bool     `json:"recordOnAir"`
	Folder       string   `json:"folder"`
	Off          []string `json:"off"`     // connections that are not used
	More         []string `json:"more"`    // other addresses of a card that are used too
	Startup      bool     `json:"startup"` // when Windows starts, it opens and goes on with what was cut
	AutoQuality  bool     `json:"autoQuality"`
	EmergencyCut bool     `json:"emergencyCut"`
	KeepSync     bool     `json:"keepSync"` // OneDrive goes on while on air
	Light        bool     `json:"light"`    // for a computer of ten years ago: 720p at 30 and nothing that is not needed
}

// Settings is what is kept between runs.
type Settings struct {
	Panel    string    `json:"panel"` // which of the panels is open
	Name     string    `json:"name"`
	Takes    []Take    `json:"takes"`
	Groups   []Group   `json:"groups"` // of the scenes, in their order
	Mics     []Mic     `json:"mics"`
	Preview  string    `json:"preview"`
	Program  string    `json:"program"`
	FadeMs   int       `json:"fadeMs"`
	Fit      string    `json:"fit"` // how the next takes will be in the picture
	Graphics []Graphic `json:"graphics"`
	Designs  []Graphic `json:"designs"` // kept to be used again in any panel
	Output   Output    `json:"output"`
	Ears     Ears      `json:"ears"`
	Space    Space     `json:"space"`
	Nodo     NodoLink  `json:"nodo"`
	Auto     Auto      `json:"auto"`
	Replay   Replay    `json:"replay"`
	Prompter Prompter  `json:"prompter"`
	Buttons  []Button  `json:"buttons"`
	Styles   []Style   `json:"styles"`
	Reel     string    `json:"reel"` // the link that controls an overlay of ReelStore
	Doing    Doing     `json:"doing"`
}

var (
	ErrNotFound = errors.New("not found")
	ErrOnAir    = errors.New("on air")
	ErrFull     = errors.New("full")
	ErrFile     = errors.New("file")
	ErrBig      = errors.New("too big")  // a picture that no card takes
	ErrLong     = errors.New("too long") // an animation for the graphics
	ErrMoving   = errors.New("moving")   // a picture that moves, where only a still one can be
	ErrStopped  = errors.New("stopped")  // the person did not want to wait
	ErrInvalid  = errors.New("invalid")
	ErrOpen     = errors.New("cannot open")
	ErrAddress  = errors.New("address")
	ErrBusy     = errors.New("busy")
	ErrEars     = errors.New("no ears") // the headphones were not chosen
	ErrNoWay    = errors.New("no connection")
	ErrEmpty    = errors.New("empty")    // nothing to play
	ErrJoined   = errors.New("srtla in") // only a server puts together what comes by several connections
)

func defaults() Settings {
	s := Settings{Name: "Mi programa", FadeMs: 500, Space: firstSpace(), Preview: "wait", Program: "wait", Graphics: firstGraphics(),
		Takes:  []Take{{ID: "wait", Name: "Espera", Kind: KindWait, Title: "", Volume: 100}},
		Output: Output{Kbps: 6000, Height: 1080, FPS: 30, RecordOnAir: true, AutoQuality: true, EmergencyCut: true}}
	s.Replay = firstReplay()
	s.Auto.Channel.Exact, s.Auto.Ads.Count = true, 1
	s.Prompter, s.Buttons, s.Styles = firstPrompter(), []Button{}, []Style{}
	_ = s.checkAuto()
	s.tidyGroups()
	return s
}

// repair leaves settings the studio can work with, whatever the file said.
func (s *Settings) repair() {
	d := defaults()
	if !slices.ContainsFunc(s.Takes, func(t Take) bool { return t.ID == "wait" }) {
		s.Takes = append(s.Takes, d.Takes...)
	}
	if len(s.Takes) > MaxTakes {
		s.Takes = s.Takes[:MaxTakes]
	}
	s.Takes = slices.DeleteFunc(s.Takes, func(t Take) bool { return t.Kind == KindSaver && t.Saver == nil })
	for i := range s.Takes { // the settings of before had no places
		if t := &s.Takes[i]; t.Kind == KindMix && len(t.Places) != len(t.Parts) || t.checkPlaces() != nil {
			t.Places = placesOf(t.Layout)
		}
	}
	s.Takes = slices.DeleteFunc(s.Takes, func(t Take) bool { return t.Kind == KindMix && s.checkInputs(&t) != nil })
	s.tidyGroups()
	for _, p := range []*string{&s.Preview, &s.Program} {
		if s.take(*p) == nil {
			*p = "wait"
		}
	}
	s.FadeMs = min(max(s.FadeMs, 100), 3000)
	if !slices.Contains(fits, s.Fit) {
		s.Fit = FitHand
	}
	if s.Name == "" {
		s.Name = d.Name
	}
	s.Output.repair()
	if s.checkAuto() != nil {
		s.Auto = Auto{}
		_ = s.checkAuto()
	}
	if s.Prompter.Size == 0 {
		s.Prompter = d.Prompter
	}
	s.Prompter.check()
	s.repairStyles()
	if b, err := checkButtons(s.Buttons); err == nil {
		s.Buttons = b
	} else {
		s.Buttons = []Button{}
	}
	if s.Graphics == nil {
		s.Graphics = []Graphic{}
	}
	if s.Designs == nil {
		s.Designs = []Graphic{}
	}
	for i := range s.Graphics {
		if s.Graphics[i].Name == "Nombre de la toma" { // what a scene was called before
			s.Graphics[i].Name = "Nombre de la escena"
		}
		if s.Graphics[i].Items == nil {
			s.Graphics[i].Items = []Item{}
		}
	}
	if s.Replay.Seconds == 0 { // from before there were
		s.Replay = d.Replay
	}
	s.Replay.check(s.moves)
	s.Space.repair()
}

func (o *Output) repair() {
	if o.Height != 720 && o.Height != 1080 {
		o.Height = 1080
	}
	if o.FPS != 60 {
		o.FPS = 30
	}
	if o.Light {
		o.Height, o.FPS, o.Kbps = 720, 30, min(o.Kbps, 4000)
	}
	o.Kbps = min(max(o.Kbps, 800), 20000)
}

func (s *Settings) checkAuto() error {
	return s.Auto.check(func(id string) bool { return s.take(id) != nil }, func(id string) bool {
		return slices.ContainsFunc(s.Mics, func(m Mic) bool { return m.ID == id })
	})
}

func (s *Settings) take(id string) *Take {
	for i := range s.Takes {
		if s.Takes[i].ID == id {
			return &s.Takes[i]
		}
	}
	return nil
}

// check says whether a take can be made, and tidies it.
func (s *Settings) check(t *Take) error {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" || len(t.Name) > 80 || len(t.Title) > 120 || len(t.Subtitle) > 120 {
		return ErrInvalid
	}
	if t.Group = strings.TrimSpace(t.Group); len(t.Group) > 60 {
		return ErrInvalid
	}
	t.Volume = min(max(t.Volume, 0), 100)
	if t.Kind != KindCamera {
		t.Audio = ""
	}
	t.Cues.tidy()
	if t.Mixer != nil {
		if t.Kind != KindCamera {
			return ErrInvalid
		}
		if o := s.deskTake(); o != nil && o.ID != t.ID {
			return ErrBusy
		}
		if err := t.Mixer.check(); err != nil {
			return err
		}
	}
	switch t.Kind {
	case KindCamera, KindScreen, KindWindow:
		if t.Device == "" {
			return ErrInvalid
		}
	case KindImage, KindVideo:
		if !filepath.IsAbs(t.File) {
			return ErrInvalid
		}
		if st, err := os.Stat(t.File); err != nil || st.IsDir() {
			return ErrNotFound
		}
		if t.Kind == KindImage {
			if err := checkSize(t.File); err != nil {
				return err
			}
			if movesIn(t.File) == movingWebP {
				return ErrMoving
			}
		}
	case KindWeb:
		var err error
		if t.URL, err = webAddress(t.URL); err != nil {
			return err
		}
		if t.Zoom != 0 && (t.Zoom < 25 || t.Zoom > 400) {
			return ErrInvalid
		}
	case KindStream:
		t.URL = strings.TrimSpace(t.URL)
		if _, err := parseStream(t.URL); err != nil {
			return err
		}
	case KindSaver:
		if t.Saver == nil {
			return ErrInvalid
		}
	case KindMix, KindPhone, KindWait:
	default:
		return ErrInvalid
	}
	return s.checkInputs(t)
}

// checkInputs looks at what a take is made of, and where each thing goes.
func (s *Settings) checkInputs(t *Take) error {
	for _, p := range t.Parts {
		if q := s.take(p); q == nil || q.Kind == KindMix {
			return ErrInvalid
		}
	}
	return t.checkPlaces()
}

const letters = "abcdefghijkmnpqrstuvwxyz23456789"

func random(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = letters[int(b[i])%len(letters)]
	}
	return string(b)
}
