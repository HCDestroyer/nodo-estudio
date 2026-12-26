package estudio

import (
	"errors"
	"slices"
)

// ReplayProgram is what was on air, without what goes over it.
const ReplayProgram = "program"

const (
	replayKbps    = 12000
	maxReplays    = 4 // cameras kept in memory at once: more only with a graphics card that is not everywhere
	maxReplaysCPU = 2
	maxClips      = 30
)

// ErrMemory is that this computer has no room for what is asked.
var ErrMemory = errors.New("memory")

// Replay says what is kept in memory to be seen again.
type Replay struct {
	On      bool     `json:"on"`
	Seconds int      `json:"seconds"` // how much of each one
	Sources []string `json:"sources"` // the program or takes
	Last    int      `json:"last"`    // how much is seen
	Speed   int      `json:"speed"`   // percent
	Tag     bool     `json:"tag"`     // the word REPETICIÓN over it
}

func (r *Replay) check(there func(string) bool) {
	r.Seconds, r.Speed = clamp(r.Seconds, 10, 60), clamp(r.Speed, 20, 100)
	r.Last = clamp(r.Last, 3, r.Seconds)
	seen := map[string]bool{}
	r.Sources = slices.DeleteFunc(slices.Clone(r.Sources), func(id string) bool {
		bad := seen[id] || id != ReplayProgram && !there(id)
		seen[id] = true
		return bad
	})
	if r.Sources == nil {
		r.Sources = []string{}
	}
}

// moves says whether a take can be seen again.
func (s *Settings) moves(id string) bool {
	t := s.take(id)
	return t != nil && canReplay(t)
}

func firstReplay() Replay {
	return Replay{Seconds: 20, Last: 8, Speed: 50, Tag: true, Sources: []string{ReplayProgram}}
}

// memory is about how many megabytes that takes.
func (r *Replay) memory() int {
	if !r.On {
		return 0
	}
	return len(r.Sources) * r.Seconds * replayKbps / 8000 * 11 / 10
}

// canReplay says whether a take moves and is not made here.
func canReplay(t *Take) bool {
	switch t.Kind {
	case KindCamera, KindPhone, KindStream, KindScreen, KindWindow, KindVideo, KindWeb, KindMix:
		return true
	}
	return false
}

// Clip is something that was seen again, kept while the program is open.
type Clip struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Name   string `json:"name"`
	At     int64  `json:"at"`
	Kept   bool   `json:"kept"` // it was copied to the folder of the recordings
	file   string
}

// ReplayState is how the replays go.
type ReplayState struct {
	Held    map[string]int `json:"held"`   // seconds in memory of each one
	Failed  []string       `json:"failed"` // those that this computer cannot keep
	Busy    string         `json:"busy"`   // the one that is being prepared
	Playing *PlayingState  `json:"playing"`
	Clips   []Clip         `json:"clips"`
	Memory  int            `json:"memory"` // megabytes
	Most    int            `json:"most"`   // how many can be kept at once
}

type PlayingState struct {
	Clip  string `json:"clip"`
	Name  string `json:"name"`
	Speed int    `json:"speed"`
	Ends  int64  `json:"ends"` // in milliseconds
}
