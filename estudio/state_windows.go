package estudio

import (
	"log"
	"math"
	"slices"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"nodo/estudio/uplink"
)

// State is all the page shows.
type State struct {
	Settings
	Has       map[string]bool   `json:"has"`   // which takes have a picture
	Sizes     map[string][2]int `json:"sizes"` // of the picture of each take, as it comes
	Air       *AirState         `json:"air"`
	Nodo      *NodoState        `json:"nodo"` // in the place of the settings', that have the key
	Panels    []PanelInfo       `json:"panels"`
	Cut       bool              `json:"cut"`      // the last run was cut while on air or recording
	LostNets  []string          `json:"lostNets"` // addresses that another router gave, of no use
	Pilot     *PilotState       `json:"pilot"`
	DeskPilot *DeskPilotState   `json:"deskPilot"` // the cameras of the ATEM, that change by themselves
	Lit       []string          `json:"lit"`       // the buttons whose thing is on
	Mixer     *MixerState       `json:"mixer"`     // the ATEM
	Recording *RecState         `json:"recording"`
	Networks  []Network         `json:"networks"`
	Review    Review            `json:"review"`
	Encoder   string            `json:"encoder"` // card or processor
	Folder    string            `json:"folder"`
	FreeGB    float64           `json:"freeGB"`
	Late      float64           `json:"late"` // % of pictures this computer could not draw in time
	Notice    string            `json:"notice"`
	Again     ReplayState       `json:"again"`
	SaveError bool              `json:"saveError"`
	EarsHeld  bool              `json:"earsHeld"` // the headphones are taken by the program too
	Version   string            `json:"version"`
	Restart   bool              `json:"restart"` // another size of picture waits for the next start
	Closing   bool              `json:"closing"` // someone pressed the X while on air
	NoWeb     bool              `json:"noWeb"`   // the part that draws web pages and graphics is missing
	Warming   bool              `json:"warming"` // that part is still starting: no graphics yet
	Native    bool              `json:"native"`  // the window draws the monitors
	Making    *Making           `json:"making"`  // an animation, for the graphics
}

// AirState is how the air goes.
type AirState struct {
	Since     int64   `json:"since"`
	Mbps      float64 `json:"mbps"`
	Kbps      int     `json:"kbps"`   // of the picture, now
	Broken    int64   `json:"broken"` // since when it does not get there
	Why       string  `json:"why"`
	Ending    bool    `json:"ending"`
	Dropped   int     `json:"dropped"`
	Many      bool    `json:"many"` // it goes by several connections
	BehindSec float64 `json:"behindSec"`
}

type RecState struct {
	Since  int64  `json:"since"`
	File   string `json:"file"`
	Ending bool   `json:"ending"`
}

// Network is a connection of this computer.
type Network struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Kind  string  `json:"kind"`
	Extra bool    `json:"extra"` // one more address of a card that is there already
	On    bool    `json:"on"`
	State string  `json:"state"`
	Mbps  float64 `json:"mbps"`
	Gives float64 `json:"gives"` // Mbit/s it gave in the last check
	RTTMs float64 `json:"rttMs"`
	Loss  float64 `json:"loss"`
	Share float64 `json:"share"` // % of what is sent now
	MB    float64 `json:"mb"`    // sent by it
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// State tells how everything is.
func (s *Studio) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := State{Settings: s.set, Has: map[string]bool{}, Sizes: map[string][2]int{}, Review: s.review, Encoder: "card", Folder: s.folder(), Notice: s.notice, SaveError: s.saveErr != nil, Networks: []Network{}}
	st.Version, st.Closing, st.NoWeb, st.EarsHeld = s.opt.Version, s.closing, s.noWeb, s.earsHeld
	st.Nodo, st.Making = s.nodo.state(), s.making.now
	st.Settings.Nodo = NodoLink{}
	st.Mixer = s.desk.state(s.set.deskTake())
	st.Panels = s.panelList()
	st.Cut, st.LostNets = s.cut.any() && s.air == nil && s.rec == nil, s.lostNets
	st.Pilot = s.pilot.state(&s.set.Auto)
	st.DeskPilot = s.deskPilotState()
	st.Lit, st.Buttons = s.lit(), append([]Button{}, s.set.Buttons...)
	st.Warming = !s.noWeb && !s.layer.drawn
	st.Again, st.Replay.Sources = s.replayState(time.Now()), slices.Clone(s.set.Replay.Sources)
	st.Graphics = slices.Clone(s.set.Graphics)
	st.Designs, st.Styles = append([]Graphic{}, s.set.Designs...), append([]Style{}, s.set.Styles...)
	st.Restart = s.set.Output.Height != s.video.Height || s.set.Output.FPS != s.video.FPS
	st.Takes, st.Mics = slices.Clone(s.set.Takes), slices.Clone(s.set.Mics)
	if st.Mics == nil {
		st.Mics = []Mic{}
	}
	if st.Output.Off = slices.Clone(st.Output.Off); st.Output.Off == nil {
		st.Output.Off = []string{}
	}
	if st.Output.More = slices.Clone(st.Output.More); st.Output.More == nil {
		st.Output.More = []string{}
	}
	if s.encoder == "obs_x264" {
		st.Encoder = "processor"
	}
	for id, o := range s.open {
		st.Has[id] = o.src == 0 || o.seen && o.lostAt.IsZero()
		if o.size[0] > 0 {
			st.Sizes[id] = o.size
		}
	}
	st.FreeGB = math.Round(free(st.Folder) / 1e9)
	st.Late = s.pace.late()
	var links []uplink.LinkStatus
	r := s.warm
	if a := s.air; a != nil {
		r = a.road
		st.Air = &AirState{Since: a.since.Unix(), Mbps: round1(a.mbps), Kbps: a.kbps, Ending: !a.ending.IsZero(), Dropped: a.dropped, Many: a.road != nil}
		if !a.broken.IsZero() {
			st.Air.Broken, st.Air.Why = a.broken.Unix(), a.why
		}
	}
	if r != nil {
		u := r.s.Status()
		links = u.Links
		if st.Air != nil {
			st.Air.BehindSec = round1(u.BehindMs / 1000)
		}
	}
	for _, n := range s.nets {
		x := Network{Extra: strings.HasSuffix(n.ID, " "+n.Key), ID: n.ID, Name: n.Name, Kind: n.Kind, On: n.Use != uplink.UseOff, State: uplink.StateIdle}
		for _, l := range links {
			if l.ID == n.ID {
				x.State, x.Mbps, x.RTTMs, x.Loss = l.State, round1(l.Mbps), math.Round(l.RTTMs), round1(l.LossPct)
				x.Share, x.MB = math.Round(l.Share), math.Round(float64(l.Bytes)/1e6)
			}
		}
		x.Gives = s.review.gives[n.ID]
		st.Networks = append(st.Networks, x)
	}
	if r := s.rec; r != nil {
		st.Recording = &RecState{Since: r.since.Unix(), File: r.file, Ending: !r.ending.IsZero()}
	}
	return st
}

// free is the room of the disk of a folder, in bytes.
func free(dir string) float64 {
	for range 8 { // the folder may not exist yet
		p, err := windows.UTF16PtrFromString(dir)
		var n uint64
		if err == nil && windows.GetDiskFreeSpaceEx(p, &n, nil, nil) == nil {
			return float64(n)
		}
		i := len(dir) - 1
		for i > 0 && dir[i] != '\\' && dir[i] != '/' {
			i--
		}
		if i <= 0 {
			return 0
		}
		dir = dir[:i]
		if len(dir) == 2 {
			dir += `\`
		}
	}
	return 0
}

// Live says whether something would be lost by closing now.
func (s *Studio) Live() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.air != nil || s.rec != nil
}

// WantsCalm says whether what may take the internet from the program has to be closed now.
func (s *Studio) WantsCalm() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.air != nil && !s.set.Output.KeepSync
}

// SetOutput changes where the program goes and how. The size of the picture changes at the next start.
func (s *Studio) SetOutput(o Output) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if o.Address != "" {
		if _, err := parseAddress(o.Address); err != nil {
			return err
		}
	}
	if s.air != nil && o.Address != s.set.Output.Address {
		return ErrOnAir
	}
	o.repair()
	if a := s.air; a != nil && o.Kbps != s.set.Output.Kbps {
		a.kbps, a.care = o.Kbps, care{}
		a.video.Update(s.airSettings(o.Kbps))
	}
	if o.Startup != s.set.Output.Startup && s.opt.Startup != nil {
		if err := s.opt.Startup(o.Startup); err != nil {
			log.Printf("startup: %v", err)
			return ErrOpen
		}
	}
	s.set.Output = o
	if s.fixedNets == nil {
		s.nets, s.lostNets = networks(o)
	}
	s.useNetworks(slices.Clone(s.nets))
	s.review = Review{}
	s.keep()
	return nil
}

// Dismiss clears the notice.
func (s *Studio) Dismiss() {
	s.mu.Lock()
	s.notice = ""
	s.mu.Unlock()
}
