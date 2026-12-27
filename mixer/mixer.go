// Package mixer controls an ATEM video mixer: which camera is on air, the next one, cut and transition. The picture does not
// come this way: it enters the studio as a camera.
//
// By the network it speaks the mixer's own protocol, so nothing has to be installed. By USB it needs Blackmagic's program,
// that brings the component Windows uses to talk with it.
package mixer

import "errors"

// Input is something the mixer can put on air.
type Input struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// Camera is whether it comes in by one of its plugs: the rest are colours, stills and the like.
	Camera bool `json:"camera"`
	// Kind is still for the picture its media player shows and black for black: they have a button of their own on the mixer.
	Kind string `json:"kind,omitempty"`
}

const (
	Still = "still"
	Black = "black"
)

// State is what the mixer says of itself.
type State struct {
	Model   string  `json:"model"`
	Inputs  []Input `json:"inputs"`
	Program int     `json:"program"`
	Preview int     `json:"preview"`
	Moving  bool    `json:"moving"` // in the middle of a transition
	Sounds  []Sound `json:"sounds"` // none when it does not tell
	Stills  Stills  `json:"stills"`
}

// Orders.
const (
	Program = "program" // with an input: straight to the air
	Preview = "preview" // with an input: the next one
	Cut     = "cut"
	Auto    = "auto"   // with the transition the mixer has chosen
	Hear    = "hear"   // with an input and how it is heard
	Volume  = "volume" // with an input and its volume
	Load    = "load"   // a file, for its store of pictures
	Choose  = "choose" // with the place of the picture that its media player shows
	Drop    = "drop"   // the same, to empty it
	Over    = "over"   // the picture goes over the cameras, or leaves
)

// Order is something for the mixer to do.
type Order struct {
	Do    string  `json:"do"`
	Input int     `json:"input,omitempty"`
	How   string  `json:"how,omitempty"`
	DB    float64 `json:"db,omitempty"`
	On    bool    `json:"on,omitempty"`
	File  string  `json:"file,omitempty"`
	Name  string  `json:"name,omitempty"`
	Where string  `json:"where,omitempty"`
	Size  int     `json:"size,omitempty"`
}

var (
	ErrNone   = errors.New("none")   // no mixer answers
	ErrDriver = errors.New("driver") // Blackmagic's component is not installed
	ErrOther  = errors.New("other")  // the component and the mixer, or this program, are of different versions
	ErrLost   = errors.New("lost")
)
